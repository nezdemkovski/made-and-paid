package actions

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/identity"
	"app/mcpoauth/clients"
	"app/mcpscope"
	"app/models"
	"app/services"
	"app/support/apierr"
)

const (
	MCPAccessRestricted identity.EventKind = "mcp_access_restricted"
	MCPCompanyEnabled   identity.EventKind = "mcp_company_enabled"
	MCPCompanyDisabled  identity.EventKind = "mcp_company_disabled"
	MCPAppConnected     identity.EventKind = "mcp_app_connected"
	MCPAppDisconnected  identity.EventKind = "mcp_app_disconnected"
)

type AssistantCompany struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Disabled bool   `json:"disabled"`
}

func AssistantCompaniesOf(ctx context.Context, userID int64) ([]AssistantCompany, error) {
	return db.Table("accounts").Join("memberships", "memberships.account_id", "=", "accounts.id").
		WhereEq("memberships.user_id", userID).WhereNotNull("memberships.accepted_at").
		Select("accounts.id", "accounts.name", "accounts.mcp_disabled as disabled").OrderBy("accounts.name").Get[AssistantCompany](ctx)
}

type ConnectedApp struct {
	DirectWrites   bool              `json:"-"`
	AccountID      int64             `json:"account_id"`
	GrantID        string            `json:"grant_id"`
	MembershipID   int64             `json:"-"`
	RegisteredName *string           `json:"-"`
	Activity       json.RawMessage   `json:"activity"`
	ID             string            `json:"id"`
	Company        string            `json:"company"`
	ClientName     string            `json:"client_name" db:"-"`
	Client         string            `json:"client"`
	Scopes         db.JSON[[]string] `json:"scopes"`
	CreatedAt      time.Time         `json:"created_at"`
	LastUsedAt     *time.Time        `json:"last_used_at"`
	ExpiresAt      time.Time         `json:"expires_at"`
}

func ConnectedAppsOf(ctx context.Context, userID int64) ([]ConnectedApp, error) {
	active := db.Table("mcp_sessions").WhereColumn("grant_id", "=", "mcp_grants.id").WhereEq("kind", models.MCPSessionAccess).WhereEq("active", true)
	connections, err := db.Table("mcp_grants").
		Join("mcp_grant_companies", "mcp_grant_companies.grant_id", "=", "mcp_grants.id").
		Join("memberships", "memberships.id", "=", "mcp_grant_companies.membership_id").
		LeftJoin("mcp_clients", "mcp_clients.id", "=", "mcp_grants.client_id").
		Join("accounts", "accounts.id", "=", "memberships.account_id").
		WhereEq("mcp_grants.user_id", userID).WhereEq("memberships.user_id", userID).WhereNotNull("memberships.accepted_at").
		WhereGt("mcp_grants.expires_at", date.Now(ctx)).WhereGt("mcp_grant_companies.expires_at", date.Now(ctx)).WhereExists(active).
		Select("memberships.account_id", "mcp_clients.name as registered_name", "mcp_grant_companies.activity", "mcp_grant_companies.id", "mcp_grant_companies.grant_id", "accounts.name as company", "mcp_grants.client_id as client", "mcp_grant_companies.scopes",
			"mcp_grants.created_at", "mcp_grant_companies.direct_writes", "mcp_grant_companies.last_used_at", "mcp_grant_companies.expires_at").
		OrderByDesc("mcp_grants.created_at").OrderByDesc("mcp_grants.id").OrderBy("accounts.name").Get[ConnectedApp](ctx)
	if err != nil {
		return nil, err
	}
	for i := range connections {
		c := &connections[i]
		c.Scopes.V = mcpscope.ConsentedScopes(c.Scopes.V, c.DirectWrites)
		c.ClientName = services.From(ctx).MCPClients.Label(c.Client, c.RegisteredName)
		if c.ClientName == "" {
			c.ClientName = c.Client
		}
	}
	return connections, nil
}

func lockConnection(ctx context.Context, userID int64, id string) (ConnectedApp, error) {
	connection, err := db.Table("mcp_grant_companies").Join("mcp_grants", "mcp_grants.id", "=", "mcp_grant_companies.grant_id").
		WhereEq("mcp_grant_companies.id", id).WhereEq("mcp_grants.user_id", userID).WhereGt("mcp_grant_companies.expires_at", date.Now(ctx)).
		Select("grant_id", "membership_id", "scopes", "client_id as client").LockForUpdate().First[ConnectedApp](ctx)
	if db.IsNotFound(err) {
		return ConnectedApp{}, apierr.NotFound("CONNECTION_NOT_FOUND", "Connection not found")
	}
	return connection, err
}

func DisconnectApp(ctx context.Context, userID int64, id string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		connection, err := lockConnection(ctx, userID, id)
		if err != nil {
			return err
		}
		if _, err = db.Table("mcp_grant_companies").WhereEq("id", id).Delete(ctx); err != nil {
			return err
		}
		return identity.Record(ctx, userID, MCPAppDisconnected, connection.Client)
	})
}

func PurgeExpiredMCPAccess(ctx context.Context) error {
	now := date.Now(ctx)
	for _, table := range []string{"mcp_grant_companies", "mcp_grants", "mcp_challenges"} {
		if _, err := db.Table(table).WhereLe("expires_at", now).Delete(ctx); err != nil {
			return err
		}
	}
	const registrationRetention = 90 * 24 * time.Hour
	if _, err := db.Table("mcp_clients").WhereLe("registered_at", now.Add(-registrationRetention)).
		WhereNotExists(db.Table("mcp_grants").WhereColumn("client_id", "=", "mcp_clients.id")).Delete(ctx); err != nil {
		return err
	}
	_, err := db.Table("mcp_requests").WhereLe("expires_at", now).WhereNotNull("review").Update(ctx, db.Values{"review": nil})
	return err
}

func RecordMCPActivity(ctx context.Context, grant string, operation mcpscope.Tool, success bool) error {
	m, _ := models.CurrentMembership(ctx)
	values := db.Values{
		"activity": db.Raw("(jsonb_build_array(jsonb_build_object('operation', ?::text, 'success', ?::boolean, 'at', ?::timestamptz)) || activity) - 10", operation, success, date.Now(ctx)),
	}
	if len(mcpscope.Companies(ctx)) > 0 {
		values["last_used_at"] = date.Now(ctx)
	}
	_, err := db.Table("mcp_grant_companies").WhereEq("grant_id", grant).WhereEq("membership_id", m.ID).Update(ctx, values)
	return err
}

func CheckMCPScopes(selected, allowed []string) error {
	invalid := apierr.New(422, "INVALID_ASSISTANT_PERMISSIONS", "Select at least one available permission").On("scopes")
	if len(selected) == 0 || len(selected) == 1 && selected[0] == clients.Offline {
		return invalid
	}
	for i, s := range selected {
		if !slices.Contains(allowed, s) || slices.Contains(selected[:i], s) {
			return invalid
		}
	}
	return nil
}

func RestrictConnectedApp(ctx context.Context, userID int64, id string, scopes []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		grant, err := lockConnection(ctx, userID, id)
		if err != nil {
			return err
		}
		if err = CheckMCPScopes(scopes, grant.Scopes.V); err != nil {
			return err
		}
		if len(scopes) == len(grant.Scopes.V) {
			return nil
		}
		values := db.Values{"scopes": db.NewJSON(scopes)}
		if slices.Contains(grant.Scopes.V, clients.Offline) && !slices.Contains(scopes, clients.Offline) {
			values["expires_at"] = db.Raw("least(expires_at, ?)", date.Now(ctx).Add(clients.AccessLifetime))
		}
		if _, err = db.Table("mcp_grant_companies").WhereEq("id", id).Update(ctx, values); err != nil {
			return err
		}
		if _, err = db.Table("mcp_requests").WhereEq("grant_id", grant.GrantID).WhereEq("membership_id", grant.MembershipID).WhereNull("result_id").Delete(ctx); err != nil {
			return err
		}
		return identity.Record(ctx, userID, MCPAccessRestricted, grant.Client)
	})
}

type CompanyMCPAccessForm struct {
	Enabled bool `json:"enabled"`
}

func (f *CompanyMCPAccessForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Enabled, rule.Required))
}

type MCPConsentCompany struct {
	AccountID int64    `json:"account_id"`
	Scopes    []string `json:"scopes"`
}

type MCPConsentForm struct {
	Nonce     string              `json:"nonce"`
	Companies []MCPConsentCompany `json:"companies"`
	Approve   bool                `json:"approve"`
}

func (f *MCPConsentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nonce, rule.Required),
		rule.Field(&f.Approve, rule.Required),
		rule.Field(&f.Companies, rule.When(f.Approve, rule.Required)),
	)
}

func SetCompanyMCPAccess(ctx context.Context, userID, accountID int64, enabled bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Table("memberships").WhereEq("account_id", accountID).WhereEq("user_id", userID).WhereEq("role", models.RoleOwner).WhereNotNull("accepted_at").SharedLock().Value[int64](ctx, "id")
		if db.IsNotFound(err) {
			return apierr.NotFound("ACCOUNT_NOT_FOUND", "Account not found")
		}
		if err != nil {
			return err
		}
		name, err := db.Table("accounts").WhereEq("id", accountID).LockForUpdate().Value[string](ctx, "name")
		if err != nil {
			return err
		}
		n, err := db.Table("accounts").WhereEq("id", accountID).WhereEq("mcp_disabled", enabled).Update(ctx, db.Values{"mcp_disabled": !enabled})
		if err != nil || n == 0 {
			return err
		}
		event := MCPCompanyEnabled
		if !enabled {
			event = MCPCompanyDisabled
			memberships := db.Table("memberships").Select("id").WhereEq("account_id", accountID)
			if _, err = db.Table("mcp_grant_companies").WhereIn("membership_id", memberships).Delete(ctx); err != nil {
				return err
			}
		}
		return identity.Record(ctx, userID, event, name)
	})
}
