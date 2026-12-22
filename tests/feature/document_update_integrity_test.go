package feature_test

import (
	"net/http"
	"testing"
)

func TestEditingANotePreservesIssuedVATAfterTheCompanyChangesMode(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	i := s.create(t, map[string]any{"lines": []any{line("Product", "1", "100", "21")}})
	s.api.Get(s.on(i.ID, "")).AssertOK().AssertJSONPath("total", "121.00")
	saveCompany(t, s.web, map[string]any{"vat_mode": "non_vat_payer", "vat_no": nil})
	s.api.PatchJSON(s.on(i.ID, ""), map[string]any{"private_note": "note only"}).AssertOK().AssertJSONPath("total", "121.00").AssertJSONPath("supplier.vat_payer", true)
}

func TestIssuedInvoiceCannotBeReturnedToDraft(t *testing.T) {
	s := newInvoicesAPI(t)
	i := s.create(t, nil)
	s.api.PostJSON(s.on(i.ID, "/paid"), nil).AssertOK()
	assertAPIError(s.api.PatchJSON(s.on(i.ID, ""), map[string]any{"draft": true}), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	s.api.Get(s.on(i.ID, "")).AssertOK().AssertJSONPath("payments.0.amount", "308.64").AssertJSONPath("status", "paid").AssertJSONPath("draft", false)
}

func TestChangingExpenseCurrencyNeedsANewExchangeRate(t *testing.T) {
	s := newInvoicesAPI(t)
	e := apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, nil))
	path := s.path("/expenses/" + itoa(e.ID))
	assertAPIError(s.api.PatchJSON(path, map[string]any{"currency": "EUR"}), http.StatusBadRequest, "DOCUMENT_EXCHANGE_RATE_REQUIRED")
	s.api.Get(path).AssertOK().AssertJSONPath("currency", "CZK")
	s.api.PatchJSON(path, map[string]any{"currency": "EUR", "exchange_rate": "25"}).AssertOK().AssertJSONPath("total_local", "25000.00")
	s.api.PatchJSON(path, map[string]any{"private_note": "note"}).AssertOK().AssertJSONPath("total_local", "25000.00")
}

func TestChangingTheNumberSeriesTypeChecksTheDestinationNamespace(t *testing.T) {
	s := newInvoicesAPI(t)
	s.create(t, map[string]any{"number": "DUP-1"})
	p := s.create(t, map[string]any{"document_type": "proforma", "number": "DUP-1"})
	assertAPIError(s.api.PatchJSON(s.on(p.ID, ""), map[string]any{"document_type": "invoice", "number": "DUP-1"}), http.StatusConflict, "NUMBER_TAKEN")
	s.api.Get(s.on(p.ID, "")).AssertOK().AssertJSONPath("document_type", "proforma")
	s.api.PatchJSON(s.on(p.ID, ""), map[string]any{"document_type": "invoice"}).AssertOK().AssertJSONPath("number", "2026-0001")
}

func TestChangingPaidCorrectionUsesSignedCoverage(t *testing.T) {
	for _, tc := range []struct{ price, status string }{{"150", "open"}, {"80", "paid"}} {
		t.Run(tc.price, func(t *testing.T) {
			s := newInvoicesAPI(t)
			becomeVatPayer(t, s.web)
			i := s.create(t, map[string]any{"lines": []any{line("Product", "1", "100", "0")}})
			v := s.api.Get(s.path("/invoices/create?correction_of=" + itoa(i.ID))).AssertOK().JSON[map[string]any]()
			v["issued_on"], v["note"] = "2026-11-05", "Correction"
			c := s.api.PostJSON(s.path("/invoices"), v).AssertCreated().JSON[invoiceView]()
			s.api.PostJSON(s.on(c.ID, "/paid"), nil).AssertOK().AssertJSONPath("status", "paid")
			s.api.PatchJSON(s.on(c.ID, ""), map[string]any{"lines": []any{line("Product", "-1", tc.price, "0")}}).AssertOK().AssertJSONPath("status", tc.status)
		})
	}
}
