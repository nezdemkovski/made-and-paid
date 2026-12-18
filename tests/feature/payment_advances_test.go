package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
)

func TestAnUntaxedAdvanceCannotBeReclaimedByPublishingOrRestoringAnInvoice(t *testing.T) {
	s := newInvoicesAPI(t)
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "none"})
	s.api.PostJSON(s.on(p.ID, "/payments"), map[string]any{"amount": "100"}).AssertCreated()
	draft := s.create(t, map[string]any{"draft": true, "proforma_id": p.ID})
	final := s.create(t, map[string]any{"proforma_id": p.ID})
	publish := map[string]any{"draft": false}
	assertAPIError(s.api.PatchJSON(s.on(draft.ID, ""), publish), http.StatusBadRequest, "PROFORMA_HAS_DOCUMENTS")
	s.api.Get(s.on(draft.ID, "")).AssertOK().AssertJSONPath("draft", true)
	s.api.Delete(s.on(final.ID, "")).AssertNoContent()
	s.api.PatchJSON(s.on(draft.ID, ""), publish).AssertOK().AssertJSONPath("advances_total", "100.00")
	assertFlashedError(submit(t, s.web.From("/trashed-invoices"), http.MethodPut, "/trashed-invoices/"+itoa(final.ID), nil), "PROFORMA_HAS_DOCUMENTS")
	s.api.Get(s.on(draft.ID, "")).AssertOK().AssertJSONPath("advances_total", "100.00")
}

func TestAPartialAdvanceRecognizesOnlyTheVATOfItsPaymentTaxDocument(t *testing.T) {
	c, _ := ownerClient(t)
	becomeVatPayer(t, c)
	b := asseco(t, c)
	p := proforma(t, c, b, "tax_document", []any{line("X", "1", "200", "21")})
	onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": "2024-12-15", "amount": "121"})
	reportPage(c, "?year=2024&basis=paid&vat=vat_only").AssertProp("report.totals.income", "21.00")
	reportPage(c, "?year=2024&basis=paid&vat=without_vat").AssertProp("report.totals.income", "100.00")
	onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": "2025-01-05", "amount": "121"})
	reportPage(c, "?year=2025&basis=paid&vat=vat_only").AssertProp("report.totals.income", "21.00")
	reportPage(c, "?year=2025&basis=paid&vat=without_vat").AssertProp("report.totals.income", "100.00")
}

func TestAProformaTaxDocumentRequiresAnActualPayment(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "none"})
	form := invoiceForm(s.buyer.ID, map[string]any{"document_type": "tax_document", "proforma_id": p.ID})
	assertAPIError(s.api.PostJSON(s.path("/invoices"), form), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	s.api.Get(s.on(p.ID, "")).AssertOK().AssertJSONCount("related", 0)
	final := s.create(t, map[string]any{"proforma_id": p.ID})
	assertAPIError(s.api.PatchJSON(s.on(final.ID, ""), map[string]any{"document_type": "tax_document"}), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	s.api.Get(s.on(final.ID, "")).AssertOK().AssertJSONPath("document_type", "invoice")
}

func TestConcurrentInvoicesDeductAnUntaxedAdvanceOnlyOnce(t *testing.T) {
	c, u := committedClient(t)
	a := memberOf(c, u, models.RoleOwner, "Advances")
	removeCommittedRow(t, c, "accounts", a.ID)
	owner := c.ActingAs(&u)
	b := asseco(t, owner)
	p := proforma(t, owner, b, "none", []any{line("Deposit", "1", "100", "0")})
	onInvoice(t, owner, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "100"})
	var responses [2]*webtest.Response
	create := func(i int, browser *laraveltest.Client) func() {
		return func() {
			responses[i] = submit(t, browser.WithoutRedirects(), http.MethodPost, "/invoices", invoiceForm(b.ID, map[string]any{"proforma_id": p.ID}))
		}
	}
	contendForRow(t, c, "invoices", p.ID, create(0, owner), create(1, c.NewBrowser().ActingAs(&u)))
	for _, res := range responses {
		res.AssertRedirectContains("/invoices/")
	}
	for _, amount := range []string{"100.00", "0.00"} {
		c.AssertDatabaseHas("invoices", db.Values{"proforma_id": p.ID, "document_type": models.DocumentTypeInvoice, "advances_total": amount})
	}
}
