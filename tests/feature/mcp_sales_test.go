package feature_test

import (
	"testing"

	"app/models"
)

func TestMCPSalesSeparatesIssuedEstimatesFromDrafts(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	issued := s.offer(t, map[string]any{"note": "estimate-secret"})
	draft := s.offer(t, map[string]any{"draft": true})
	inv := s.create(t, map[string]any{"draft": true})
	mcpCall(t, api, "list_estimates", map[string]any{"filter": "active"}).
		AssertJSONCount("result.structuredContent.items", 1).AssertJSONPath("result.structuredContent.items.0.id", issued.ID).
		AssertDontSee(issued.Token).AssertDontSee("estimate-secret").AssertDontSee(*s.buyer.Email)
	mcpCall(t, api, "get_estimate", map[string]any{"id": issued.ID}).
		AssertJSONPath("result.structuredContent.expires_on", "2026-12-02").AssertJSONPath("result.structuredContent.total", "8000.00").
		AssertJSONPath("result.structuredContent.display_status", "open").AssertDontSee(issued.Token).AssertDontSee("estimate-secret")
	mcpCall(t, api, "get_estimate", map[string]any{"id": draft.ID}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "ESTIMATE_NOT_FOUND")
	mcpCall(t, api, "list_document_drafts", map[string]any{}).AssertJSONCount("result.structuredContent.items", 2).
		AssertJSONFragment(map[string]any{"id": draft.ID, "kind": "estimate"}).AssertJSONFragment(map[string]any{"id": inv.ID, "kind": "invoice"}).
		AssertDontSee(draft.Token).AssertDontSee(*s.buyer.Email)
	s.api.PostJSON(s.onEstimate(issued.ID, "/order"), nil).AssertOK()
	mcpCall(t, api, "list_estimates", map[string]any{"filter": "ordered"}).AssertJSONPath("result.structuredContent.items.0.status", "ordered")
}

func TestMCPSalesFiltersTemplateSchedulesAndProtectsMail(t *testing.T) {
	s := newInvAPISession(t)
	api := mcpClient(t, s.web, s.account)
	buyer := s.contact("Acme")
	path := s.base + "/generators"
	template := idOfJSON(s.api.PostJSON(path, generatorForm(buyer.ID, map[string]any{"name": "Once"})).AssertCreated())
	recurring := idOfJSON(s.api.PostJSON(path, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-05", "note": "hidden-note"})).AssertCreated())
	for filter, id := range map[bool]int64{true: recurring, false: template} {
		mcpCall(t, api, "list_invoice_templates", map[string]any{"recurring": filter}).
			AssertJSONCount("result.structuredContent.items", 1).AssertJSONPath("result.structuredContent.items.0.id", id).AssertDontSee("hidden-note")
	}
	mcpCall(t, api, "get_invoice_template", map[string]any{"id": recurring}).
		AssertJSONPath("result.structuredContent.next_occurrence_on", "2026-12-05").AssertJSONPath("result.structuredContent.state", "active").AssertDontSee("hidden-note")
	saveEmailSettings(t, s.web, map[string]any{"scheduled_emails_enabled": true, "send_emails_since": "08:00", "send_emails_until": "11:00"})
	inv := issue(t, s.web, invoiceForm(emailedCustomer(t, s.web).ID, nil))
	form := draftForm(emailDraftOf(s.web, "/invoices/"+itoa(inv.ID)))
	form["body"] = "private-body"
	emailInvoice(t, s.web, inv.ID, form, "EMAIL_SCHEDULED")
	mcpCall(t, api, "list_scheduled_emails", map[string]any{}).
		AssertJSONCount("result.structuredContent.items", 1).AssertJSONPath("result.structuredContent.items.0.invoice_id", inv.ID).
		AssertDontSee("private-body").AssertDontSee("@").AssertDontSee("subject")
	s.guest.AssertDatabaseCount("email_messages", 1)
}

func TestMCPSalesInventoryValuesAndMovementAccess(t *testing.T) {
	s := newInvAPISession(t)
	api := mcpClient(t, s.web, s.account)
	item := addStock(t, s.web, "SR-1", map[string]any{"private_note": "hidden-note"})
	mcpCall(t, api, "list_inventory_items", map[string]any{"query": "hidden-note"}).AssertJSONCount("result.structuredContent.items", 0)
	mcpCall(t, api, "list_inventory_items", map[string]any{"query": "sr-1"}).AssertJSONCount("result.structuredContent.items", 1).
		AssertJSONPath("result.structuredContent.items.0.sale_value", "2000.00").AssertDontSee("hidden-note")
	mcpCall(t, api, "get_inventory_item", map[string]any{"id": item.ID}).
		AssertJSONPath("result.structuredContent.average_cost", "100.00").AssertJSONPath("result.structuredContent.currency", "CZK").AssertDontSee("hidden-note")
	picked := line("Stock", "2", "100", "0")
	picked["inventory_item_id"] = item.ID
	expense := record(t, s.web, expenseForm(s.contact("Supplier").ID, map[string]any{"lines": []any{picked}}))
	move := expenseMove(stockOf(s.web, item.ID), expense.ID)
	if move == nil {
		t.Fatal("missing expense receipt")
	}
	args := map[string]any{"id": move.ID}
	mcpCall(t, api, "get_inventory_move", args).AssertJSONPath("result.structuredContent.expense_id", expense.ID).
		AssertJSONPath("result.structuredContent.local_unit_price", "100.00000")
	_, reader := mcpMember(t, s.apiOwner, models.RoleRead, models.SectionInvoices)
	mcpCall(t, reader, "get_inventory_move", args).AssertJSONPath("result.structuredContent.quantity", "2.000").AssertDontSee("expense_id")
	mcpCall(t, reader, "list_inventory_moves", map[string]any{"inventory_item_id": item.ID}).
		AssertJSONCount("result.structuredContent.items", 2).AssertDontSee("expense_id")
}

func TestMCPSalesToolsRequireInvoiceVisibility(t *testing.T) {
	s := newInvAPISession(t)
	_, reader := mcpMember(t, s.apiOwner, models.RoleRead, models.SectionExpenses)
	for _, name := range []string{"list_estimates", "get_estimate", "list_invoice_templates", "get_invoice_template", "list_document_drafts", "list_scheduled_emails", "list_inventory_items", "get_inventory_item", "list_inventory_moves", "get_inventory_move"} {
		mcpCall(t, reader, name, map[string]any{}).AssertJSONPath("error.code", -32602).AssertJSONMissingPath("result")
	}
}

func TestMCPSalesReadsExcludeOtherCompanies(t *testing.T) {
	s := newInvAPISession(t)
	api := mcpClient(t, s.web, s.account)
	other, _ := strangerWithAccount(s.guest.NewBrowser())
	buyer := asseco(t, other)
	quote := offer(t, other, estimateForm(buyer.ID, nil))
	template := saveGenerator(t, other, generatorForm(buyer.ID, nil))
	item := addStock(t, other, "FOREIGN", nil)
	for tool, tc := range map[string]struct {
		id    int64
		error string
	}{
		"get_estimate":         {quote.ID, "ESTIMATE_NOT_FOUND"},
		"get_invoice_template": {template.ID, "TEMPLATE_NOT_FOUND"},
		"get_inventory_item":   {item.ID, "INVENTORY_ITEM_NOT_FOUND"},
		"get_inventory_move":   {lastMove(item).ID, "INVENTORY_MOVE_NOT_FOUND"},
	} {
		mcpCall(t, api, tool, map[string]any{"id": tc.id}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", tc.error).AssertJSONMissingPath("result.structuredContent")
	}
	for _, tool := range []string{"list_estimates", "list_invoice_templates", "list_inventory_items", "list_inventory_moves"} {
		mcpCall(t, api, tool, map[string]any{}).AssertJSONCount("result.structuredContent.items", 0)
	}
}
