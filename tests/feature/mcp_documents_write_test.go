package feature_test

import (
	"testing"

	"app/models"
)

func TestMCPDocumentsDraftPreviewAndIssue(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	becomeVatPayer(t, s.web)
	for _, kind := range []string{"invoice", "estimate"} {
		t.Run(kind, func(t *testing.T) {
			input := map[string]any{"contact_id": s.buyer.ID, "lines": []any{line("Consulting", "2", "125", "21")}}
			mcpCall(t, api, "preview_"+kind, input).AssertJSONPath("result.structuredContent.total", "302.50").AssertJSONPath("result.structuredContent.client_name", s.buyer.Name)
			s.guest.AssertDatabaseCount(kind+"s", 0)
			save := "save_" + kind + "_draft"
			id := mcpResult(mcpConfirmed(t, api, s.web, save, input)).ID
			if id == 0 {
				t.Fatal("missing draft id")
			}
			key := kind + "_id"
			target := map[string]any{key: id}
			mcpConfirmed(t, api, s.web, save, map[string]any{key: id, "note": "Reviewed"}).AssertJSONPath("result.structuredContent.id", id)
			s.guest.AssertDatabaseHas(kind+"s", map[string]any{"id": id, "draft": true, "note": "Reviewed"})
			mcpConfirmed(t, api, s.web, "issue_"+kind, target).AssertJSONPath("result.structuredContent.id", id)
			s.guest.AssertDatabaseHas(kind+"s", map[string]any{"id": id, "draft": false, "total": "302.50"})
			if kind == "invoice" {
				s.guest.AssertDatabaseHas("events", map[string]any{"invoice_id": id, "name": models.EventInvoiceCreated})
			}
			mcpConfirmed(t, api, s.web, save, target).AssertJSONPath("result.isError", true)
			mcpWrite(t, api, "issue_"+kind, target).AssertJSONPath("result.isError", true)
		})
	}
}

func TestMCPDocumentsTemplatesAndSchedules(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	const save = "save_invoice_template"
	const schedule = "set_recurring_invoice_schedule"
	input := map[string]any{"name": "Monthly", "contact_id": s.buyer.ID, "recurring": true, "send_email": true, "lines": []any{line("Consulting", "2", "125", "0")}}
	mcpConfirmed(t, api, s.web, save, input).AssertJSONPath("result.isError", true)
	input["start_on"] = "2026-12-05"
	id := mcpResult(mcpConfirmed(t, api, s.web, save, input)).ID
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": id, "recurring": true, "active": true, "send_email": true})
	mcpConfirmed(t, api, s.web, schedule, map[string]any{"generator_id": id, "active": false}).AssertJSONPath("result.structuredContent.id", id)
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": id, "active": false})
	mcpWrite(t, api, schedule, map[string]any{"generator_id": id, "active": true, "next_occurrence_on": "2025-11-02"}).AssertJSONPath("result.isError", true)
	mcpConfirmed(t, api, s.web, schedule, map[string]any{"generator_id": id, "active": true, "next_occurrence_on": "2026-12-11"}).AssertJSONPath("result.structuredContent.id", id)
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": id, "active": true, "next_occurrence_on": "2026-12-11"})
	copyID := mcpResult(mcpConfirmed(t, api, s.web, save, map[string]any{"from_generator_id": id, "name": "Once"})).ID
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": copyID, "recurring": false, "send_email": false, "name": "Once", "total": "250.00"})
	mcpConfirmed(t, api, s.web, save, map[string]any{"generator_id": copyID, "name": "Renamed"}).AssertJSONPath("result.structuredContent.id", copyID)
	mcpCall(t, api, "preview_invoice", map[string]any{"from_generator_id": copyID}).AssertJSONPath("result.structuredContent.total", "250.00")
	scheduledCopy := mcpResult(mcpConfirmed(t, api, s.web, save, map[string]any{"from_generator_id": id, "name": "Scheduled", "recurring": true, "start_on": "2027-01-15"})).ID
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": scheduledCopy, "recurring": true, "send_email": false, "next_occurrence_on": "2027-01-15"})
	s.guest.AssertDatabaseCount("invoices", 0)
}

func TestMCPDocumentsSourceAndWritePermissions(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	_, reader := mcpMember(t, s.apiOwner, models.RoleRead, models.SectionInvoices)
	other, _ := strangerWithAccount(s.guest.NewBrowser())
	foreign := issue(t, other, invoiceForm(asseco(t, other).ID, map[string]any{"note": "Other company"}))
	input := map[string]any{"from_invoice_id": foreign.ID}
	mcpCall(t, api, "preview_invoice", input).AssertJSONPath("result.isError", true)
	mcpConfirmed(t, api, s.web, "save_invoice_draft", input).AssertJSONPath("result.isError", true)
	mcpConfirmed(t, api, s.web, "save_invoice_draft", map[string]any{"invoice_id": foreign.ID, "note": "Wrong company"}).AssertJSONPath("result.isError", true)
	s.guest.AssertDatabaseHas("invoices", map[string]any{"id": foreign.ID, "note": "Other company", "draft": false})
	input = map[string]any{"contact_id": s.buyer.ID, "lines": []any{line("Consulting", "2", "125", "0")}}
	mcpCall(t, reader, "preview_invoice", input).AssertJSONPath("result.structuredContent.total", "250.00")
	mcpWrite(t, reader, "save_invoice_draft", input).AssertJSONPath("error.code", -32602)
	stock := addStock(t, other, "MCP-X", nil)
	input["lines"] = []any{map[string]any{"name": "Stock", "quantity": "1", "unit_price": "100", "vat_rate": "0", "inventory_item_id": stock.ID}}
	mcpConfirmed(t, api, s.web, "save_invoice_draft", input).AssertJSONPath("result.isError", true)
	s.guest.AssertDatabaseCount("invoices", 1)
}

func TestMCPDocumentsLocalCurrency(t *testing.T) {
	for _, tc := range []struct{ country, currency string }{{"DE", "EUR"}, {"US", "USD"}} {
		t.Run(tc.country, func(t *testing.T) {
			s := newInvoicesAPI(t)
			api := mcpClient(t, s.web, s.account)
			companyIn(t, s.web, s.account, tc.country)
			input := map[string]any{"contact_id": s.buyer.ID, "currency": tc.currency, "lines": []any{line("Consulting", "2", "13.17", "0")}}
			mcpCall(t, api, "preview_invoice", input).AssertJSONPath("result.structuredContent.local_currency", tc.currency).AssertJSONPath("result.structuredContent.total_local", "26.34")
			id := mcpResult(mcpConfirmed(t, api, s.web, "save_invoice_draft", input)).ID
			mcpConfirmed(t, api, s.web, "issue_invoice", map[string]any{"invoice_id": id}).AssertJSONPath("result.structuredContent.id", id)
			s.guest.AssertDatabaseHas("invoices", map[string]any{"id": id, "currency": tc.currency, "total_local": "26.34", "draft": false})
		})
	}
}
