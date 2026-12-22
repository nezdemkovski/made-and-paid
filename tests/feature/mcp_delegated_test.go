package feature_test

import (
	"crypto/rand"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"
	"golang.org/x/oauth2"

	"app/mcpoauth"
	"app/mcpscope"
	"app/models"
)

func (a mcpAuthorization) grant(t *testing.T, scopes string) delegatedPair {
	t.Helper()
	a.params.Set("scope", scopes)
	a.params.Set("state", rand.Text())
	a.verifier = oauth2.GenerateVerifier()
	a.params.Set("code_challenge", oauth2.S256ChallengeFromVerifier(a.verifier))
	return a.token(a.exchange(t)).AssertOK().JSON[delegatedPair]()
}

func (a mcpAuthorization) refresh(token string) url.Values {
	return url.Values{"client_id": {mcpoauth.ClientID}, "grant_type": {"refresh_token"}, "refresh_token": {token}, "resource": {a.resource}}
}

func (a mcpAuthorization) invoke(t *testing.T, token, name string, args map[string]any) *webtest.Response {
	t.Helper()
	return mcpCall(t, a.guest.WithToken(token), name, args)
}

func (a mcpAuthorization) assertCatalog(t *testing.T, token string, expected []string) {
	t.Helper()
	res := mcpRequest(t, a.guest.WithToken(token), "tools/list", map[string]any{}).
		AssertOK().AssertJSONPath("result.cacheScope", "private").JSON[struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}]()
	var actual []string
	for _, tool := range res.Result.Tools {
		actual = append(actual, tool.Name)
	}
	slices.Sort(actual)
	slices.Sort(expected)
	if !slices.Equal(actual, expected) {
		t.Fatalf("delegated catalog %v, want %v", actual, expected)
	}
}

func TestMCPDelegatedCatalogFollowsScopesAndCompanyCountry(t *testing.T) {
	for _, country := range []string{"CZ", "DE", "US"} {
		t.Run(country, func(t *testing.T) {
			a := startMCPAuthorization(t)
			companyIn(t, a.web, a.account, country)
			var reads []string
			for _, scope := range mcpscope.All() {
				if strings.HasSuffix(scope, ":read") {
					reads = append(reads, scope)
				}
			}
			reader := a.grant(t, strings.Join(reads, " "))
			expected := expectedMCPTools(country, models.AllSections...)
			a.assertCatalog(t, reader.Access, expected)
			for _, name := range mcpWriteTools {
				a.call(reader.Access, name).AssertOK().AssertJSONPath("error.code", -32602).AssertJSONMissingPath("result")
			}
			writer := a.grant(t, strings.Join(mcpscope.All(), " "))
			a.assertCatalog(t, writer.Access, append(expected, mcpWriteTools...))
			if country != "CZ" {
				for _, name := range []string{"get_vat_threshold", "get_vat_summary", "get_income_tax_estimate"} {
					a.call(writer.Access, name).AssertOK().AssertJSONPath("error.code", -32602)
				}
			}
			a.guest.AssertDatabaseEmpty("mcp_requests")
		})
	}
}

func TestMCPDelegatedScopesCannotExpandOnRefreshOrOverrideMembership(t *testing.T) {
	a := startMCPAuthorization(t)
	company := a.grant(t, "company:read offline_access")
	a.assertCatalog(t, company.Access, []string{"get_company_context"})
	a.call(company.Access, "find_contacts").AssertJSONPath("error.code", -32602)
	q := a.refresh(company.Refresh)
	q.Set("scope", "company:read contacts:read")
	a.token(q).AssertBadRequest().AssertJSONPath("error", "invalid_scope")
	reader := a.grant(t, "contacts:read")
	a.assertCatalog(t, reader.Access, []string{"get_contact", "find_contacts"})
	a.call(reader.Access, "get_company_context").AssertJSONPath("error.code", -32602)
	a.call(reader.Access, "create_contact").AssertJSONPath("error.code", -32602)
	a.account = memberOf(a.guest, a.user, models.RoleWrite, "Client")
	writer := a.grant(t, "contacts:read contacts:write")
	a.assertCatalog(t, writer.Access, []string{"get_contact", "find_contacts", "create_contact", "update_contact"})
	if _, err := db.Table("memberships").WhereEq("account_id", a.account.ID).WhereEq("user_id", a.user.ID).Update(a.guest.Context(), db.Values{"role": models.RoleRead}); err != nil {
		t.Fatal(err)
	}
	a.assertCatalog(t, writer.Access, []string{"get_contact", "find_contacts"})
	a.call(writer.Access, "create_contact").AssertJSONPath("error.code", -32602)
}

func TestMCPDelegatedApprovalFollowsTheGrantAcrossTokenRotation(t *testing.T) {
	a := startMCPAuthorization(t)
	inv := issue(t, a.web, invoiceForm(asseco(t, a.web).ID, nil))
	const scopes = "invoices:read mail:send offline_access"
	first := a.grant(t, scopes)
	second := a.grant(t, scopes)
	request := map[string]any{"request_id": rand.Text(), "input": map[string]any{"invoice_id": inv.ID, "to": "buyer@example.com", "subject": "Services", "body": "Your invoice", "attach_pdf": false}}
	call := func(token string) *webtest.Response {
		return a.invoke(t, token, "send_document_email", request).AssertJSONMissingPath("result.isError")
	}
	proposal := mcpResult(call(first.Access))
	path := "/mcp/approvals/" + itoa(proposal.ApprovalID)
	a.web.Get(path).AssertOK().AssertInertia("MCPApprovals/Show").AssertProp("approval.client", mcpoauth.ClientID).
		AssertProp("approval.client_name", "MCP Inspector")
	submit(t, a.web, http.MethodPatch, path, map[string]any{"approve": true}).AssertRedirect(path)
	other := mcpResult(call(second.Access))
	if other.ApprovalID == 0 || other.ApprovalID == proposal.ApprovalID {
		t.Fatal("separate consent must require separate approval")
	}
	a.guest.AssertDatabaseEmpty("email_messages")
	otherPath := "/mcp/approvals/" + itoa(other.ApprovalID)
	a.web.Get(otherPath).AssertOK()
	revoke := url.Values{"client_id": {mcpoauth.ClientID}, "token": {second.Access}}
	a.guest.PostBody("/mcp/revoke", "application/x-www-form-urlencoded", []byte(revoke.Encode())).AssertOK()
	a.web.Get(otherPath).AssertNotFound()
	submit(t, a.web, http.MethodPatch, otherPath, map[string]any{"approve": true}).AssertNotFound()
	rotated := a.token(a.refresh(first.Refresh)).AssertOK().JSON[delegatedPair]()
	id := workspaceResultID(t, call(rotated.Access))
	call(rotated.Access).AssertJSONPath("result.structuredContent.id", id)
	a.guest.AssertDatabaseHas("email_messages", db.Values{"id": id})
	a.guest.AssertDatabaseCount("email_messages", 1)
}

func TestMCPDelegatedAttachmentsRequireTheMatchingDocumentScope(t *testing.T) {
	a := startMCPAuthorization(t)
	contact := asseco(t, a.web)
	inv := issue(t, a.web, invoiceForm(contact.ID, nil))
	exp := record(t, a.web, expenseForm(contact.ID, nil))
	invoice := map[string]any{"document_type": "invoice", "document_id": inv.ID}
	expense := map[string]any{"document_type": "expense", "document_id": exp.ID}
	withoutFiles := a.grant(t, "invoices:read expenses:read")
	a.call(withoutFiles.Access, "get_document_attachment").AssertJSONPath("error.code", -32602)
	a.call(withoutFiles.Access, "get_document_pdf").AssertJSONPath("error.code", -32602)
	invoices := a.grant(t, "files:read invoices:read")
	expenses := a.grant(t, "files:read expenses:read")
	a.invoke(t, invoices.Access, "get_document_attachment", invoice).AssertJSONCount("result.structuredContent.attachments", 0)
	a.invoke(t, invoices.Access, "get_document_attachment", expense).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "FILE_NOT_FOUND").AssertJSONMissingPath("result.structuredContent")
	a.invoke(t, expenses.Access, "get_document_attachment", expense).AssertJSONCount("result.structuredContent.attachments", 0)
	a.invoke(t, expenses.Access, "get_document_attachment", invoice).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "FILE_NOT_FOUND").AssertJSONMissingPath("result.structuredContent")
	a.call(expenses.Access, "get_document_pdf").AssertJSONPath("error.code", -32602)
}

func TestMCPDelegatedMovementLinksRequireDocumentAccess(t *testing.T) {
	a := startMCPAuthorization(t)
	bank := newBankAccount(a.web, "CZK")
	contact := asseco(t, a.web)
	item := addStock(t, a.web, "SR-1", nil)
	picked := line("Stock", "1", "100", "0")
	picked["inventory_item_id"] = item.ID
	lines := map[string]any{"lines": []any{picked}}
	exp := record(t, a.web, expenseForm(contact.ID, lines))
	inv := issue(t, a.web, invoiceForm(contact.ID, lines))
	payment := map[string]any{"paid_on": "2026-11-05", "amount": "100", "bank_account_id": bank.ID}
	onExpense(t, a.web, http.MethodPost, exp.ID, "/payments", payment, "PAYMENT_RECORDED")
	onInvoice(t, a.web, http.MethodPost, inv.ID, "/payments", payment)
	limited := a.grant(t, "inventory:read banking:read")
	full := a.grant(t, "inventory:read banking:read invoices:read expenses:read")
	moves := map[string]any{"inventory_item_id": item.ID}
	a.invoke(t, limited.Access, "list_inventory_moves", moves).AssertJSONCount("result.structuredContent.items", 3).
		AssertDontSee("invoice_id").AssertDontSee("expense_id")
	a.invoke(t, full.Access, "list_inventory_moves", moves).AssertJSONFragment(map[string]any{"invoice_id": inv.ID}).
		AssertJSONFragment(map[string]any{"expense_id": exp.ID})
	movements := ledgerOf(a.web, bank.ID).Movements
	if len(movements) != 2 {
		t.Fatal("expected invoice and expense movements")
	}
	for _, movement := range movements {
		if movement.Document == nil {
			t.Fatal("expected a linked payment")
		}
		args := map[string]any{"id": movement.ID}
		a.invoke(t, limited.Access, "get_bank_movement", args).AssertJSONPath("result.structuredContent.id", movement.ID).
			AssertJSONMissingPath("result.structuredContent.document")
		a.invoke(t, full.Access, "get_bank_movement", args).AssertJSONPath("result.structuredContent.document.id", movement.Document.ID).
			AssertJSONPath("result.structuredContent.document.type", movement.Document.Type)
	}
}
