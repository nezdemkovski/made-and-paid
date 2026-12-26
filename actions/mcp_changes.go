package actions

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/mcpoauth/clients"
	"app/mcpscope"
	"app/models"
	"app/services"
	"app/support/apierr"
)

type MCPErrorCode string

const (
	MCPRequestConflict        MCPErrorCode = "REQUEST_CONFLICT"
	MCPApprovalExpired        MCPErrorCode = "APPROVAL_EXPIRED"
	MCPRequestNotFound        MCPErrorCode = "REQUEST_NOT_FOUND"
	MCPApprovalDenied         MCPErrorCode = "APPROVAL_DENIED"
	MCPDocumentSourceConflict MCPErrorCode = "DOCUMENT_SOURCE_CONFLICT"
	MCPInvalidRequestID       MCPErrorCode = "INVALID_REQUEST_ID"
)

type MCPChange struct {
	approvedContentHash string

	Operation        mcpscope.Tool
	Key              string
	Input            json.RawMessage
	Run              func(context.Context) (int64, error)
	Preview          func(context.Context) (any, error)
	RequiresApproval func(any) bool
}

type MCPResult struct {
	Pending     bool   `json:"pending,omitempty"`
	RequestID   string `json:"request_id,omitempty"`
	ID          int64  `json:"id,omitempty"`
	ApprovalID  int64  `json:"approval_id,omitempty"`
	ApprovalURL string `json:"approval_url,omitempty"`
}

type mcpRequest struct {
	ID           int64
	MembershipID int64
	Operation    mcpscope.Tool
	Digest       string
	Version      *string
	Review       *string
	Approved     *bool
	ExpiresAt    time.Time
	ResultID     *int64
}

var mcpRequestKey = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,128}$`)
var errMCPConflict = apierr.Conflict(string(MCPRequestConflict), "Use a fresh request ID for a different operation")
var errMCPExpired = apierr.Conflict(string(MCPApprovalExpired), "Request a new approval")
var errMCPUnavailable = apierr.NotFound(string(MCPRequestNotFound), "Request unavailable")

const mcpApprovalLifetime = 10 * time.Minute

type mcpWriteGrantKey struct{}

func WithMCPWriteGrant(ctx context.Context, grantID string) context.Context {
	return context.WithValue(ctx, mcpWriteGrantKey{}, grantID)
}

func activeMCPGrants(ctx context.Context, membershipID int64) *db.Query {
	return db.Table("mcp_grants").Join("mcp_grant_companies", "mcp_grant_companies.grant_id", "=", "mcp_grants.id").WhereGt("mcp_grant_companies.expires_at", date.Now(ctx)).Join("mcp_sessions", "mcp_sessions.grant_id", "=", "mcp_grants.id").
		WhereEq("membership_id", membershipID).WhereGt("mcp_grants.expires_at", date.Now(ctx)).
		WhereEq("kind", models.MCPSessionAccess).WhereEq("active", true)
}

func mcpOperationGrants(ctx context.Context, membershipID, userID int64, operation mcpscope.Tool) *db.Query {
	return activeMCPGrants(ctx, membershipID).WhereEq("mcp_grants.user_id", userID).
		WhereRaw("(direct_writes or ?)", operation == mcpscope.SendDocumentEmail).
		WhereRaw("jsonb_exists(scopes, ?)", mcpscope.Required(operation))
}

func approvedMailAllowed(ctx context.Context, m models.EmailMessage, sender models.Membership) (bool, error) {
	if !mcpWriter(sender) || sender.UserID == nil {
		return false, nil
	}
	clientID, err := mcpOperationGrants(ctx, sender.ID, *sender.UserID, mcpscope.SendDocumentEmail).
		WhereRaw(`exists (select 1 from mcp_requests r join accounts a on a.id = r.account_id
   where r.grant_id = mcp_grants.id and r.membership_id = mcp_grant_companies.membership_id
    and r.account_id = ? and not a.mcp_disabled and r.operation = ? and r.approved and r.result_id = ?)`, m.AccountID, mcpscope.SendDocumentEmail, m.ID).Value[string](ctx, "mcp_grants.client_id")
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	resource := strings.TrimSuffix(config.From(ctx).App.URL, "/") + clients.ResourcePath
	return services.From(ctx).MCPClients.AllowsScope(ctx, clientID, resource, string(mcpscope.Required(mcpscope.SendDocumentEmail)))
}

func ApplyMCPChange(ctx context.Context, change MCPChange) (MCPResult, error) {
	m, ok := models.CurrentMembership(ctx)
	u := models.CurrentUser(ctx)
	grant, _ := ctx.Value(mcpWriteGrantKey{}).(string)
	if !ok || u == nil || !mcpWriter(m) || grant == "" {
		return MCPResult{}, errMCPUnavailable
	}
	if !mcpRequestKey.MatchString(change.Key) {
		return MCPResult{}, apierr.BadRequest(string(MCPInvalidRequestID), "Invalid request key")
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(change.Input))
	return db.TransactionValue(ctx, func(ctx context.Context) (MCPResult, error) {
		now := date.Now(ctx)
		current, err := model.Query[models.Membership]().Scope(models.AcceptedMemberships(u.ID)).WhereEq("id", m.ID).WhereEq("account_id", m.AccountID).SharedLock().First(ctx)
		if db.IsNotFound(err) || err == nil && mcpGrant(current) != mcpGrant(m) {
			return MCPResult{}, errMCPUnavailable
		}
		if err != nil {
			return MCPResult{}, err
		}
		_, err = db.Table("companies").Join("accounts", "accounts.id", "=", "companies.account_id").WhereEq("accounts.id", m.AccountID).WhereEq("accounts.mcp_disabled", false).WhereEq("companies.country", currentCountry(ctx)).LockForUpdate().Value[string](ctx, "companies.country")
		if db.IsNotFound(err) {
			return MCPResult{}, errMCPUnavailable
		}
		if err != nil {
			return MCPResult{}, err
		}
		_, err = mcpOperationGrants(ctx, m.ID, u.ID, change.Operation).WhereEq("mcp_grants.id", grant).SharedLock().Value[string](ctx, "mcp_grants.id")
		if db.IsNotFound(err) {
			return MCPResult{}, errMCPUnavailable
		}
		if err != nil {
			return MCPResult{}, err
		}
		_, err = db.Table("mcp_requests").InsertOrIgnore(ctx, db.Values{
			"account_id": m.AccountID, "membership_id": m.ID, "grant_id": grant, "request_key": change.Key,
			"operation": change.Operation, "digest": digest, "expires_at": now.Add(mcpApprovalLifetime),
		})
		if err != nil {
			return MCPResult{}, err
		}
		row, err := db.Table("mcp_requests").WhereEq("account_id", m.AccountID).WhereEq("grant_id", grant).WhereEq("request_key", change.Key).LockForUpdate().First[mcpRequest](ctx)
		if err != nil {
			return MCPResult{}, err
		}
		if row.MembershipID != m.ID || row.Operation != change.Operation || row.Digest != digest {
			return MCPResult{}, errMCPConflict
		}
		if row.ResultID != nil {
			return MCPResult{ID: *row.ResultID}, nil
		}
		q := db.Table("mcp_requests").WhereEq("id", row.ID)

		if row.Approved != nil && !*row.Approved {
			return MCPResult{}, apierr.Conflict(string(MCPApprovalDenied), "Declined")
		}
		if !row.ExpiresAt.After(now) {
			return MCPResult{}, errMCPExpired
		}
		version, review, needsApproval, err := change.review(ctx, m.AccountID)
		version = mcpGrant(m) + version
		if err != nil {
			return MCPResult{}, err
		}
		if row.Version != nil && *row.Version != version {
			return MCPResult{}, errMCPExpired
		}
		if row.Approved == nil && needsApproval {
			if row.Version == nil {
				ciphertext, err := crypt.EncryptString(ctx, string(review))
				if err != nil {
					return MCPResult{}, err
				}
				if _, err = q.Update(ctx, db.Values{"version": version, "review": ciphertext}); err != nil {
					return MCPResult{}, err
				}
			}
			link, err := urls.Route(ctx, "mcp-approvals.show", "approval", row.ID)
			return MCPResult{Pending: true, RequestID: change.Key, ApprovalID: row.ID, ApprovalURL: link}, err
		}
		id, err := change.Run(ctx)
		if err != nil {
			return MCPResult{}, err
		}
		if change.approvedContentHash != "" {
			if _, err = db.Table("email_messages").WhereEq("account_id", m.AccountID).WhereEq("id", id).Update(ctx, db.Values{"approved_content_hash": change.approvedContentHash}); err != nil {
				return MCPResult{}, err
			}
		}
		_, err = q.Update(ctx, db.Values{"result_id": id, "review": nil})
		return MCPResult{ID: id}, err
	})
}

func (change *MCPChange) review(ctx context.Context, accountID int64) (string, []byte, bool, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(change.Input, &fields); err != nil {
		return "", nil, false, err
	}
	hash := sha256.New()
	for _, ref := range []struct{ field, table string }{
		{"invoice_id", "invoices"}, {"from_invoice_id", "invoices"}, {"proforma_id", "invoices"}, {"from_estimate_id", "estimates"}, {"estimate_id", "estimates"}, {"expense_id", "expenses"}, {"generator_id", "generators"}, {"from_generator_id", "generators"},
		{"expense_generator_id", "expense_generators"}, {"file_id", "files"}, {"task_id", "todos"}, {"inventory_item_id", "inventory_items"},
		{"bank_account_id", "bank_accounts"}, {"contact_id", "contacts"}, {"deal_id", "deals"},
	} {
		var id int64
		if raw := fields[ref.field]; raw == nil || json.Unmarshal(raw, &id) != nil || id == 0 {
			continue
		}
		row, err := db.Table(ref.table).WhereEq("account_id", accountID).WhereEq("id", id).
			SelectRaw("to_jsonb(" + ref.table + ")::text as snapshot").LockForUpdate().First[struct{ Snapshot string }](ctx)
		if db.IsNotFound(err) {
			return "", nil, false, errMCPUnavailable
		}
		if err != nil {
			return "", nil, false, err
		}
		if change.Operation != mcpscope.SendDocumentEmail || (ref.field != "invoice_id" && ref.field != "estimate_id") {
			hash.Write([]byte(row.Snapshot))
		}
	}
	preview, err := change.Preview(ctx)
	if err != nil {
		return "", nil, false, err
	}
	if template, ok := preview.(MCPTemplatePreview); ok && template.SendEmail && template.ContactID != nil {
		contact, err := findForUpdate[models.Contact](ctx, accountID, *template.ContactID)
		if err != nil {
			return "", nil, false, err
		}
		template.Recipient = ValueOr(contact.Email, "")
		preview = template
	}
	needsApproval := change.RequiresApproval != nil && change.RequiresApproval(preview)
	if !needsApproval {
		return "", nil, false, nil
	}
	review, err := json.Marshal(struct {
		Input  json.RawMessage `json:"input"`
		Effect any             `json:"effect"`
	}{change.Input, preview})
	if err != nil {
		return "", nil, false, err
	}
	if mail, ok := preview.(MCPMailEffect); ok {
		change.approvedContentHash = mail.contentHash
		hash.Write([]byte(mail.contentHash))
	}
	hash.Write(review)
	hash.Write([]byte(models.Today(ctx).String()))
	return fmt.Sprintf("%x", hash.Sum(nil)), review, true, nil
}

type MCPApproval struct {
	Executed   bool            `json:"executed"`
	ID         int64           `json:"id"`
	Operation  mcpscope.Tool   `json:"operation"`
	Review     json.RawMessage `json:"review"`
	Approved   *bool           `json:"approved"`
	ExpiresAt  time.Time       `json:"expires_at"`
	ClientName string          `json:"client_name"`
	Client     string          `json:"client"`
	Company    string          `json:"company"`
}

func mcpWriter(m models.Membership) bool {
	return m.Role == models.RoleOwner || m.Role == models.RoleWrite
}

func mcpGrant(m models.Membership) string {
	return fmt.Sprintf("%x:", sha256.Sum256([]byte(fmt.Sprint(m.Role, m.Sections.V))))
}

func mcpApprovalQuery(ctx context.Context, id int64) (*db.Query, error) {
	user := models.CurrentUser(ctx)
	m, err := model.Query[models.Membership]().Scope(models.AcceptedMemberships(user.ID)).
		WhereRaw("id = (select membership_id from mcp_requests where id = ?)", id).First(ctx)
	if db.IsNotFound(err) || err == nil && !mcpWriter(m) {
		return nil, errMCPUnavailable
	}
	if err != nil {
		return nil, err
	}
	active := activeMCPGrants(ctx, m.ID).WhereEq("user_id", user.ID).WhereColumn("mcp_grants.id", "=", "mcp_requests.grant_id")
	return db.Table("mcp_requests").WhereEq("account_id", m.AccountID).WhereEq("membership_id", m.ID).
		WhereEq("id", id).WhereGt("expires_at", date.Now(ctx)).WhereRaw("version like ?", mcpGrant(m)+"%").WhereExists(active), nil
}

func MCPApprovalOf(ctx context.Context, id int64) (MCPApproval, error) {
	q, err := mcpApprovalQuery(ctx, id)
	if err != nil {
		return MCPApproval{}, err
	}
	row, err := q.Select("id", "operation", "review", "approved", "expires_at", "result_id").
		SelectRaw("(select c.name from mcp_clients c join mcp_grants g on g.client_id=c.id where g.id=mcp_requests.grant_id) as registered_name").
		SelectRaw("(select client_id from mcp_grants where id=mcp_requests.grant_id) as client").
		SelectRaw("(select name from accounts where id=mcp_requests.account_id) as company").First[struct {
		ID             int64
		ResultID       *int64
		Operation      mcpscope.Tool
		Review         *string
		Approved       *bool
		ExpiresAt      time.Time
		Client         string
		RegisteredName *string
		Company        string
	}](ctx)
	if db.IsNotFound(err) {
		return MCPApproval{}, errMCPUnavailable
	}
	if err != nil {
		return MCPApproval{}, err
	}
	result := MCPApproval{ID: id, Executed: row.ResultID != nil, Operation: row.Operation, ExpiresAt: row.ExpiresAt, Approved: row.Approved, Client: row.Client, Company: row.Company, ClientName: services.From(ctx).MCPClients.Label(row.Client, row.RegisteredName)}
	if result.ClientName == "" {
		return MCPApproval{}, errMCPUnavailable
	}
	if row.Review != nil && row.Approved == nil {
		plain, err := crypt.DecryptString(ctx, *row.Review)
		if err != nil {
			return MCPApproval{}, err
		}
		result.Review = json.RawMessage(plain)
	} else if row.Approved == nil {
		return MCPApproval{}, errMCPUnavailable
	}
	return result, nil
}

type MCPApprovalForm struct {
	Approve bool `json:"approve"`
}

func (f *MCPApprovalForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Approve, rule.Required))
}

func DecideMCPApproval(ctx context.Context, id int64, approve bool) error {
	q, err := mcpApprovalQuery(ctx, id)
	if err != nil {
		return err
	}
	n, err := q.WhereNull("approved").WhereNotNull("review").Update(ctx, db.Values{"approved": approve, "review": nil})
	if err != nil {
		return err
	}
	if n == 0 {
		return errMCPUnavailable
	}
	return nil
}

func MCPDecisionReady(ctx context.Context, id int64) (bool, error) {
	q, err := mcpApprovalQuery(ctx, id)
	if err != nil {
		return false, err
	}
	row, err := q.Select("approved", "expires_at").First[mcpRequest](ctx)
	if db.IsNotFound(err) {
		return false, errMCPUnavailable
	}
	return row.Approved != nil || !row.ExpiresAt.After(date.Now(ctx)), err
}
