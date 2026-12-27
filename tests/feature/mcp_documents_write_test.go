package feature_test

import (
	"maps"
	"testing"

	"app/database/factories"
	"app/mcpscope"
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"
)

func TestMCPDocumentsDraftPreviewAndIssue(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	becomeVatPayer(t, s.web)
	for _, tc := range []struct {
		kind                 string
		preview, save, issue mcpscope.Tool
	}{
		{"invoice", mcpscope.PreviewInvoice, mcpscope.SaveInvoiceDraft, mcpscope.IssueInvoice},
		{"estimate", mcpscope.PreviewEstimate, mcpscope.SaveEstimateDraft, mcpscope.IssueEstimate},
	} {
		kind := tc.kind
		t.Run(kind, func(t *testing.T) {
			input := map[string]any{"contact_id": s.buyer.ID, "lines": []any{line("Consulting", "2", "125", "21")}}
			mcpCall(t, api, string(tc.preview), input).AssertJSONPath("result.structuredContent.total", "302.50").AssertJSONPath("result.structuredContent.client_name", s.buyer.Name)
			s.guest.AssertDatabaseCount(kind+"s", 0)
			save := tc.save
			id := mcpResult(mcpConfirmed(t, api, s.web, save, input)).ID
			if id == 0 {
				t.Fatal("missing draft id")
			}
			key := kind + "_id"
			target := map[string]any{key: id}
			mcpConfirmed(t, api, s.web, save, map[string]any{key: id, "note": "Reviewed"}).AssertJSONPath("result.structuredContent.id", id)
			s.guest.AssertDatabaseHas(kind+"s", map[string]any{"id": id, "draft": true, "note": "Reviewed"})
			mcpConfirmed(t, api, s.web, tc.issue, target).AssertJSONPath("result.structuredContent.id", id)
			s.guest.AssertDatabaseHas(kind+"s", map[string]any{"id": id, "draft": false, "total": "302.50"})
			if tc.issue == mcpscope.IssueInvoice {
				s.guest.AssertDatabaseHas("events", map[string]any{"invoice_id": id, "name": models.EventInvoiceCreated})
			}
			mcpConfirmed(t, api, s.web, save, map[string]any{key: id, "note": "Late"}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "DRAFT_REQUIRED")
			mcpWrite(t, api, tc.issue, target).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "DRAFT_REQUIRED")
			s.guest.AssertDatabaseCount(kind+"s", 1)
			s.guest.AssertDatabaseHas(kind+"s", map[string]any{"id": id, "draft": false, "note": "Reviewed", "total": "302.50"})
		})
	}
}

func TestMCPInvoiceDraftInputMappingPreservesPreviewAndPatch(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	input := map[string]any{
		"contact_id": s.buyer.ID, "issued_on": "  2026-12-03  ", "note": "  Reviewed  ",
		"due": 12, "lines": []any{line("  Consulting  ", "  2.0  ", "  125.25  ", "0")},
	}
	queued := queuetest.New(s.guest)
	for _, tc := range []struct {
		key   string
		value any
		field string
	}{
		{"issued_on", "2026-02-29", "issued_on"},
		{"lines", []any{line("Consulting", "2", "unclear", "0")}, "lines.0.unit_price"},
	} {
		bad := maps.Clone(input)
		bad[tc.key] = tc.value
		message := "Invalid field: " + tc.field + ". Correct the value."
		mcpCall(t, api, "preview_invoice", bad).AssertJSONPath("result.isError", true).
			AssertJSONPath("result.content.0.text", message)
		mcpWrite(t, api, mcpscope.SaveInvoiceDraft, bad).AssertJSONPath("result.isError", true).
			AssertJSONPath("result.content.0.text", message+" Use a new request_id for changed input.")
	}
	queued.AssertNothingPushed()
	s.guest.AssertDatabaseCount("invoices", 0)

	mcpCall(t, api, "preview_invoice", input).AssertJSONPath("result.structuredContent.total", "250.50").
		AssertJSONPath("result.structuredContent.lines.0.name", "Consulting").
		AssertJSONPath("result.structuredContent.due_on", "2026-12-15")
	id := mcpResult(mcpWrite(t, api, mcpscope.SaveInvoiceDraft, input)).ID
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": id, "note": "Reviewed", "total": "250.50", "due_on": "2026-12-15"})
	patch := map[string]any{"invoice_id": id, "due": 0}
	mcpWrite(t, api, mcpscope.SaveInvoiceDraft, patch).AssertJSONPath("result.structuredContent.id", id)
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": id, "note": "Reviewed", "total": "250.50", "due_on": "2026-12-03"})

	patch["note"] = nil
	mcpWrite(t, api, mcpscope.SaveInvoiceDraft, patch).AssertJSONPath("result.structuredContent.id", id)
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": id, "note": "Reviewed", "total": "250.50", "due_on": "2026-12-03"})

	patch["note"] = "  "
	mcpWrite(t, api, mcpscope.SaveInvoiceDraft, patch).AssertJSONPath("result.structuredContent.id", id)
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": id, "note": nil, "total": "250.50", "due_on": "2026-12-03"})

	jobsBefore := len(queued.Pushed[any]())
	patch["lines"] = []any{line("Consulting", "bad", "125.25", "0")}
	mcpCall(t, api, "preview_invoice", patch).AssertJSONPath("result.isError", true).
		AssertJSONPath("result.content.0.text", "Invalid field: lines.0.quantity. Correct the value.")
	mcpWrite(t, api, mcpscope.SaveInvoiceDraft, patch).AssertJSONPath("result.isError", true).
		AssertJSONPath("result.content.0.text", "Invalid field: lines.0.quantity. Correct the value. Use a new request_id for changed input.")
	if got := len(queued.Pushed[any]()); got != jobsBefore {
		t.Fatalf("rejected update queued %d jobs", got-jobsBefore)
	}
	s.guest.AssertDatabaseCount("invoices", 1)
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": id, "note": nil, "total": "250.50", "due_on": "2026-12-03"})
}

func TestMCPDocumentsTemplatesAndSchedules(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	update := func(email string) map[string]any { return map[string]any{"contact_id": s.buyer.ID, "email": email} }
	mcpWrite(t, api, mcpscope.UpdateContact, update("old@example.com")).AssertJSONPath("result.structuredContent.id", s.buyer.ID)
	const save = mcpscope.SaveInvoiceTemplate
	const schedule = mcpscope.SetRecurringInvoiceSchedule
	input := map[string]any{"name": "Monthly", "contact_id": s.buyer.ID, "recurring": true, "send_email": true, "lines": []any{line("Consulting", "2", "125", "0")}}
	mcpConfirmed(t, api, s.web, save, input).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "START_REQUIRED")
	s.guest.AssertDatabaseCount("generators", 0)
	input["start_on"] = "2026-12-05"
	id := mcpResult(mcpConfirmed(t, api, s.web, save, input)).ID
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": id, "recurring": true, "active": true, "send_email": true})
	mcpWrite(t, api, save, map[string]any{"generator_id": id, "name": "Monthly renamed"}).AssertJSONPath("result.structuredContent.id", id)
	mcpCall(t, api, "get_invoice_template", map[string]any{"id": id}).AssertJSONPath("result.structuredContent.lines.0.name", "Consulting")
	mcpWrite(t, api, mcpscope.UpdateContact, update("old@example.com")).AssertJSONPath("result.structuredContent.id", s.buyer.ID)
	mcpWrite(t, api, mcpscope.UpdateContact, map[string]any{"contact_id": s.buyer.ID, "city": "Brno"}).AssertJSONPath("result.structuredContent.id", s.buyer.ID)
	for _, recipient := range []string{"new@example.com", ""} {
		proposal := mcpResult(mcpWrite(t, api, mcpscope.UpdateContact, update(recipient)))
		s.web.Get("/mcp/approvals/"+itoa(proposal.ApprovalID)).AssertOK().AssertProp("approval.review.effect.previous_email", "old@example.com").AssertProp("approval.review.effect.new_email", recipient).
			AssertProp("approval.review.effect.automatic_invoice_templates.0.name", "Monthly renamed")
	}
	s.guest.AssertDatabaseHas("contacts", map[string]any{"id": s.buyer.ID, "email": "old@example.com"})
	proposal := mcpResult(mcpWrite(t, api, save, map[string]any{"generator_id": id, "lines": []any{line("Review", "1", "100", "0")}}))
	s.web.Get("/mcp/approvals/"+itoa(proposal.ApprovalID)).AssertOK().AssertProp("approval.review.effect.recurring", true)
	mcpConfirmed(t, api, s.web, schedule, map[string]any{"generator_id": id, "active": false}).AssertJSONPath("result.structuredContent.id", id)
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": id, "active": false})
	mcpWrite(t, api, mcpscope.UpdateContact, update("paused@example.com")).AssertJSONPath("result.structuredContent.id", s.buyer.ID)
	mcpWrite(t, api, schedule, map[string]any{"generator_id": id, "active": true, "next_occurrence_on": "2025-11-02"}).AssertJSONPath("result.isError", true).
		AssertJSONPath("result.content.0.text", "NEXT_OCCURRENCE_IN_PAST. Check next_occurrence_on. Use a new request_id for changed input.")
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": id, "active": false})
	mcpConfirmed(t, api, s.web, schedule, map[string]any{"generator_id": id, "active": true, "next_occurrence_on": "2026-12-11"}).AssertJSONPath("result.structuredContent.id", id)
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": id, "active": true, "next_occurrence_on": "2026-12-11"})
	copyID := mcpResult(mcpConfirmed(t, api, s.web, save, map[string]any{"from_generator_id": id, "name": "Once"})).ID
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": copyID, "recurring": false, "send_email": false, "name": "Once", "total": "250.00"})
	mcpConfirmed(t, api, s.web, save, map[string]any{"generator_id": copyID, "name": "Renamed"}).AssertJSONPath("result.structuredContent.id", copyID)
	mcpCall(t, api, "preview_invoice", map[string]any{"from_generator_id": copyID}).AssertJSONPath("result.structuredContent.total", "250.00")
	scheduledCopy := mcpResult(mcpConfirmed(t, api, s.web, save, map[string]any{"from_generator_id": id, "name": "Scheduled", "recurring": true, "start_on": "2027-01-15"})).ID
	s.guest.AssertDatabaseHas("generators", map[string]any{"id": scheduledCopy, "recurring": true, "send_email": false, "next_occurrence_on": "2027-01-15"})
	mcpWrite(t, api, save, map[string]any{"generator_id": id, "recurring": false}).AssertJSONPath("result.structuredContent.id", id)
	s.guest.AssertDatabaseCount("invoices", 0)
}

func TestMCPDocumentsSourceAndWritePermissions(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	_, reader := mcpMember(t, s.apiOwner, models.RoleRead, models.SectionInvoices)
	other, _ := strangerWithAccount(s.guest.NewBrowser())
	foreign := issue(t, other, invoiceForm(asseco(t, other).ID, map[string]any{"note": "Other company"}))
	input := map[string]any{"from_invoice_id": foreign.ID}
	mcpCall(t, api, "preview_invoice", input).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "INVOICE_NOT_FOUND")
	mcpConfirmed(t, api, s.web, mcpscope.SaveInvoiceDraft, input).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "REQUEST_NOT_FOUND. Stop this operation and dependent steps.")
	mcpConfirmed(t, api, s.web, mcpscope.SaveInvoiceDraft, map[string]any{"invoice_id": foreign.ID, "note": "Wrong company"}).AssertJSONPath("result.isError", true).
		AssertJSONPath("result.content.0.text", "REQUEST_NOT_FOUND. Stop this operation and dependent steps.")
	s.guest.AssertDatabaseCount("invoices", 1)
	s.guest.AssertDatabaseHas("invoices", map[string]any{"id": foreign.ID, "note": "Other company", "draft": false})
	input = map[string]any{"contact_id": s.buyer.ID, "lines": []any{line("Consulting", "2", "125", "0")}}
	mcpCall(t, reader, "preview_invoice", input).AssertJSONPath("result.structuredContent.total", "250.00")
	mcpWrite(t, reader, mcpscope.SaveInvoiceDraft, input).AssertJSONPath("error.code", -32602)
	stock := addStock(t, other, "MCP-X", nil)
	input["lines"] = []any{map[string]any{"name": "Stock", "quantity": "1", "unit_price": "100", "vat_rate": "0", "inventory_item_id": stock.ID}}
	mcpConfirmed(t, api, s.web, mcpscope.SaveInvoiceDraft, input).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "INVENTORY_ITEM_NOT_FOUND")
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
			id := mcpResult(mcpConfirmed(t, api, s.web, mcpscope.SaveInvoiceDraft, input)).ID
			mcpConfirmed(t, api, s.web, mcpscope.IssueInvoice, map[string]any{"invoice_id": id}).AssertJSONPath("result.structuredContent.id", id)
			s.guest.AssertDatabaseHas("invoices", map[string]any{"id": id, "currency": tc.currency, "total_local": "26.34", "draft": false})
		})
	}
}

func TestMCPCopyByIssueDatePreservesLinesAndOnlySavesOneDraft(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	becomeVatPayer(t, s.web)
	buyer := asseco(t, s.web)
	source := s.create(t, map[string]any{"contact_id": buyer.ID, "transferred_tax_liability": true, "reverse_charge_code": "4", "issued_on": "2026-01-31", "due_on": "2026-02-14", "lines": []any{line("Design", "1.25", "12.34", "0"), line("Review", "2", "15", "0")}})
	filters := map[string]any{"issued_from": "2026-01-01", "issued_to": "2026-01-31", "due_from": "2026-02-01", "contact_id": buyer.ID, "status": models.InvoiceOpen, "page": 1}
	mcpCall(t, api, "list_invoices", filters).AssertJSONPath("result.structuredContent.invoices.0.id", source.ID).AssertJSONMissingPath("result.structuredContent.invoices.0.lines")
	filters["issued_from"] = "2026-01-31"
	mcpCall(t, api, "list_invoices", filters).AssertJSONPath("result.structuredContent.invoices.0.id", source.ID)
	filters["contact_id"] = s.guest.Create(factories.Contact.For(&s.account)).ID
	mcpCall(t, api, "list_invoices", filters).AssertJSONCount("result.structuredContent.invoices", 0)
	filters["contact_id"] = buyer.ID
	filters["issued_from"] = "2026-02-01"
	filters["issued_to"] = "2026-02-28"
	mcpCall(t, api, "list_invoices", filters).AssertJSONCount("result.structuredContent.invoices", 0)
	filters["issued_to"] = "2025-12-31"
	mcpCall(t, api, "list_invoices", filters).AssertJSONPath("result.content.0.text", "INVALID_ISSUED_TO. Check issued_to.")
	mcpCall(t, api, "get_invoice", map[string]any{"id": source.ID}).AssertJSONPath("result.structuredContent.reverse_charge_code", "4").AssertJSONPath("result.structuredContent.lines.0.quantity", "1.25").AssertJSONPath("result.structuredContent.lines.1.name", "Review")
	input := map[string]any{"from_invoice_id": source.ID, "issued_on": "2026-02-01", "due_on": "2026-02-15"}
	mcpCall(t, api, "preview_invoice", input).AssertJSONPath("result.structuredContent.transferred_tax_liability", true).AssertJSONPath("result.structuredContent.reverse_charge_code", "4").AssertJSONPath("result.structuredContent.taxable_fulfillment_due", "2026-02-01").AssertJSONPath("result.structuredContent.due_on", "2026-02-15").AssertJSONPath("result.structuredContent.total", "45.43")
	req := map[string]any{"request_id": "copy", "input": input}
	id := mcpResult(mcpCall(t, api, "save_invoice_draft", req)).ID
	mcpCall(t, api, "save_invoice_draft", req).AssertJSONPath("result.structuredContent.id", id)
	s.guest.AssertDatabaseHas("invoices", map[string]any{"id": id, "draft": true, "issued_on": "2026-02-01", "taxable_fulfillment_due": "2026-02-01", "due_on": "2026-02-15", "total": "45.43"})
	mcpCall(t, api, "preview_invoice", map[string]any{"invoice_id": id}).AssertJSONPath("result.structuredContent.reverse_charge_code", "4").AssertJSONPath("result.structuredContent.lines.0.name", "Design").AssertJSONPath("result.structuredContent.lines.0.quantity", "1.25").AssertJSONPath("result.structuredContent.lines.0.unit_price", "12.34").AssertJSONPath("result.structuredContent.lines.1.name", "Review").AssertJSONPath("result.structuredContent.lines.1.quantity", "2").AssertJSONPath("result.structuredContent.lines.1.unit_price", "15")
	s.guest.AssertDatabaseCount("invoices", 2)
	s.guest.AssertDatabaseCount("email_messages", 0)
}

func TestMCPFiscalisedIssueQueuesOneSaleWithoutReview(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	api := mcpClient(t, s.client, s.account)
	input := map[string]any{"contact_id": asseco(t, s.client).ID, "lines": []any{line("Design", "1", "100", "0")}}
	id := workspaceResultID(t, mcpWrite(t, api, mcpscope.SaveInvoiceDraft, input))
	target := map[string]any{"invoice_id": id}
	mcpCall(t, api, "preview_invoice", target).AssertJSONPath("result.structuredContent.fiscalization", true)
	req := map[string]any{"request_id": "issue", "input": target}
	for range 2 {
		mcpCall(t, api, "issue_invoice", req).AssertJSONPath("result.structuredContent.id", id)
	}
	if sale := eetSaleOf(t, s.client, id, models.EetSaleKindSale); sale.Status != models.EetPending {
		t.Fatalf("unexpected sale %v", sale.Status)
	}
	s.client.AssertDatabaseCount("eet_sales", 1)
}

func TestMCPBatchOfTenDraftsNeedsNoApproval(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	for range 10 {
		workspaceResultID(t, mcpWrite(t, api, mcpscope.SaveInvoiceDraft, map[string]any{"contact_id": s.buyer.ID, "lines": []any{line("Design", "1", "100", "0")}}))
	}
	s.guest.AssertDatabaseCount("invoices", 10)
	s.guest.AssertDatabaseEmpty("email_messages")
}

func TestMCPShowsAMissingGermanTaxNumberBeforeIssuing(t *testing.T) {
	s := newInvoicesAPI(t)
	api := mcpClient(t, s.web, s.account)
	companyIn(t, s.web, s.account, "DE")
	effect := func(name mcpscope.Tool, args map[string]any) *webtest.Response {
		t.Helper()
		return s.web.Get("/mcp/approvals/" + itoa(mcpResult(mcpWrite(t, api, name, args)).ApprovalID)).AssertOK()
	}
	input := map[string]any{"contact_id": s.buyer.ID, "currency": "EUR", "lines": []any{line("Consulting", "1", "100", "0")}}
	draft := workspaceResultID(t, mcpWrite(t, api, mcpscope.SaveInvoiceDraft, input))
	mcpCall(t, api, string(mcpscope.PreviewInvoice), map[string]any{"invoice_id": draft}).AssertJSONMissingPath("result.structuredContent.tax_number_due")
	if _, err := db.Table("companies").WhereEq("account_id", s.account.ID).Update(s.web.Context(), db.Values{"identities": db.NewJSON(models.Identities{})}); err != nil {
		t.Fatal(err)
	}
	mcpCall(t, api, string(mcpscope.PreviewInvoice), map[string]any{"invoice_id": draft}).AssertJSONPath("result.structuredContent.tax_number_due", true)
	proforma := s.create(t, map[string]any{"document_type": "proforma", "draft": true, "currency": "EUR", "lines": input["lines"]}).ID
	mcpCall(t, api, string(mcpscope.PreviewInvoice), map[string]any{"invoice_id": proforma}).AssertJSONMissingPath("result.structuredContent.tax_number_due")
	template := map[string]any{"name": "Monthly", "contact_id": s.buyer.ID, "currency": "EUR", "recurring": true, "start_on": "2026-12-05", "lines": input["lines"]}
	effect(mcpscope.SaveInvoiceTemplate, template).AssertProp("approval.review.effect.tax_number_due", true)
	effect(mcpscope.SaveInvoiceTemplate, map[string]any{"name": "Advance", "document_type": "proforma", "contact_id": s.buyer.ID, "currency": "EUR", "recurring": true, "start_on": "2026-12-05", "lines": input["lines"]}).AssertPropMissing("approval.review.effect.tax_number_due")
	monthly := mcpResult(mcpConfirmed(t, api, s.web, mcpscope.SaveInvoiceTemplate, template)).ID
	mcpConfirmed(t, api, s.web, mcpscope.SetRecurringInvoiceSchedule, map[string]any{"generator_id": monthly, "active": false}).AssertJSONPath("result.structuredContent.id", monthly)
	effect(mcpscope.SetRecurringInvoiceSchedule, map[string]any{"generator_id": monthly, "active": true}).AssertProp("approval.review.effect.tax_number_due", true)
}
