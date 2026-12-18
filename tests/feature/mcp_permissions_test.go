package feature_test

import (
	"crypto/rand"
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestMCPApprovalUsesTheConnectedCompanyWithoutSwitchingTheBrowser(t *testing.T) {
	a := startMCPAuthorization(t)
	original := a.account
	a.account = memberOf(a.guest, a.user, models.RoleWrite, "Second company")
	pair := a.grant(t, "contacts:write")
	request := map[string]any{"request_id": rand.Text(), "input": map[string]any{"name": "North", "country": "CZ"}}
	create := func() int64 {
		result := mcpResult(a.invoke(t, pair.Access, "create_contact", request).AssertJSONMissingPath("result.isError"))
		if result.ID != 0 {
			return result.ID
		}
		path := "/mcp/approvals/" + itoa(result.ApprovalID)
		a.web.Get(path).AssertOK().AssertProp("approval.company", a.account.Name)
		submit(t, a.web, http.MethodPatch, path, map[string]any{"approve": true}).AssertRedirect(path)
		return 0
	}
	if create() != 0 {
		t.Fatal("skipped approval")
	}
	id := create()
	a.guest.AssertDatabaseHas("contacts", db.Values{"id": id, "account_id": a.account.ID})
	a.guest.AssertDatabaseMissing("contacts", db.Values{"name": "North", "account_id": original.ID})
}

func TestMCPActivityOnlyIncludesAuthorizedSources(t *testing.T) {
	a := startMCPAuthorization(t)
	a.guest.TravelTo(day(t, "2026-12-03"))
	bank := newBankAccount(a.web, "CZK")
	imported(t, a.web, bank.ID, "test.gpc", gpc(gpcLine{amount: 120, vs: "42", name: "Unmatched"}), nil)
	task := todosOf(a.web, "")[0]
	c := asseco(t, a.web)
	sell(t, a.web, c.ID, "2026-05-17", "1000", nil)
	pair := a.grant(t, "activity:read tasks:write invoices:read")
	a.call(pair.Access, "list_events").AssertSee("invoice_created").AssertDontSee("bank_statement_imported").AssertDontSee("contact_created")
	a.call(pair.Access, "list_tasks").AssertDontSee("unpaired_payment")
	request := map[string]any{"request_id": rand.Text(), "input": map[string]any{"task_id": task.ID}}
	a.invoke(t, pair.Access, "resolve_task", request).AssertJSONPath("result.isError", true)
	a.guest.AssertDatabaseEmpty("mcp_requests")
	a.guest.AssertDatabaseHas("bank_movements", db.Values{"id": task.Movement.ID, "pairing_state": models.PairingUnpaired})
}

func TestMCPOAuthRejectsChangedPermissionsBeforeConsent(t *testing.T) {
	a := startMCPAuthorization(t)
	a.account = memberOf(a.guest, a.user, models.RoleRead, "Second company")
	nonce := a.web.Get("/oauth/authorize?" + a.params.Encode()).AssertOK().Prop[string]("nonce")
	if _, err := db.Table("memberships").WhereEq("account_id", a.account.ID).WhereEq("user_id", a.user.ID).Update(a.guest.Context(), db.Values{"role": models.RoleWrite}); err != nil {
		t.Fatal(err)
	}
	submit(t, a.web, http.MethodPost, "/oauth/authorize", map[string]any{"nonce": nonce, "approve": true, "companies": []any{map[string]any{"account_id": a.account.ID, "scopes": []string{"company:read", "offline_access"}}}}).AssertForbidden()
	a.guest.AssertDatabaseEmpty("mcp_grants")
}

func TestMCPIndividualPermissionsExposeOnlyTheirOwnTools(t *testing.T) {
	for scope, names := range map[string][]string{
		"company:read":    {"get_company_context"},
		"invoices:read":   {"list_invoices", "get_invoice", "list_estimates", "get_estimate", "list_invoice_templates", "get_invoice_template", "list_document_drafts", "preview_invoice", "preview_estimate"},
		"contacts:read":   {"find_contacts", "get_contact"},
		"mail:read":       {"list_scheduled_emails"},
		"invoices:write":  {"save_invoice_draft", "save_estimate_draft", "mark_document_sent", "set_estimate_outcome"},
		"invoices:issue":  {"issue_invoice", "issue_estimate", "issue_payment_tax_document"},
		"payments:write":  {"record_invoice_payment", "record_expense_payment"},
		"mail:send":       {"send_document_email"},
		"templates:write": {"save_invoice_template"},
		"schedules:write": {"set_recurring_invoice_schedule", "save_recurring_expense", "set_recurring_expense_schedule"},
		"files:read":      {},
		"expenses:read":   {"list_expenses", "get_expense", "preview_expense", "list_recurring_expenses", "get_recurring_expense"},
		"expenses:write":  {"create_expense", "update_expense"},
		"inbox:read":      {"list_inbox_files"},
		"inbox:write":     {"update_inbox_note"},
		"banking:read":    {"list_ledger_accounts", "get_ledger_account", "list_bank_movements", "get_bank_movement"},
		"inventory:read":  {"list_inventory_items", "get_inventory_item", "list_inventory_moves", "get_inventory_move"},
		"inventory:write": {"create_inventory_item", "update_inventory_item", "record_inventory_move"},
		"contacts:write":  {"create_contact", "update_contact"},
		"deals:read":      {"list_deals", "get_deal"},
		"deals:write":     {"create_deal", "move_deal", "add_deal_next_step", "complete_deal_next_step"},
		"activity:read":   {"list_events", "list_tasks"},
		"tasks:write":     {"resolve_task", "reopen_task"},
		"settings:read":   {"list_payment_accounts", "list_number_series", "list_tags", "list_exchange_rates"},
		"reports:read":    {"get_financial_summary", "get_report_rankings", "get_goal_progress", "get_tag_breakdown"},
		"taxes:read":      {"get_vat_threshold", "get_vat_summary", "get_income_tax_estimate"},
		"exports:read":    {"list_exports"},
	} {
		t.Run(scope, func(t *testing.T) {
			a := startMCPAuthorization(t)
			pair := a.grant(t, scope)
			a.assertCatalog(t, pair.Access, names)
		})
	}
}

func TestMCPRequiresBearerWithoutQueryCredentials(t *testing.T) {
	a := startMCPAuthorization(t)
	pair := a.grant(t, "company:read")
	a.guest.WithToken(pair.Access).WithHeader("Accept", "application/json, text/event-stream").PostBody("/mcp?access_token=ignored", "application/json", []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)).AssertUnauthorized()
}
