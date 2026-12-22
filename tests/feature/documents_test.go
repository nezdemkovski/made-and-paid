package feature_test

import (
	"maps"
	"net/http"
	"testing"
)

func TestDocumentCurrencyCannotChangeAfterAPartialOrFullPayment(t *testing.T) {
	for kind, code := range map[string]string{"invoices": "INVOICE_STATE_UNCHANGED", "expenses": "EXPENSE_STATE_UNCHANGED"} {
		t.Run(kind, func(t *testing.T) {
			s := newInvoicesAPI(t)
			var id int64
			if kind == "invoices" {
				id = s.create(t, map[string]any{"lines": []any{line("X", "1", "1000", "0")}}).ID
			} else {
				id = apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, nil)).ID
			}
			path := s.path("/" + kind + "/" + itoa(id))
			for _, payment := range []struct{ amount, status, paid string }{
				{"300", "open", "300.00"}, {"700", "paid", "1000.00"},
			} {
				s.api.PostJSON(path+"/payments", map[string]any{"paid_on": "2026-11-02", "amount": payment.amount}).AssertCreated()
				s.api.PatchJSON(path, map[string]any{"private_note": payment.status}).AssertOK().AssertJSONPath("status", payment.status)
				assertAPIError(s.api.PatchJSON(path, map[string]any{"currency": "EUR", "exchange_rate": "25"}), http.StatusBadRequest, code).AssertJSONCount("errors.currency", 1)
				s.api.Get(path).AssertOK().AssertJSONPath("currency", "CZK").AssertJSONPath("paid_amount", payment.paid).AssertJSONPath("status", payment.status)
			}
		})
	}
}

func TestUndoCancellationRestoresPayment(t *testing.T) {
	c, _ := ownerClient(t)
	b := asseco(t, c)
	i := issue(t, c, invoiceForm(b.ID, map[string]any{"lines": []any{line("X", "1", "100", "0")}}))
	onInvoice(t, c, "POST", i.ID, "/paid", nil).AssertProp("invoice.paid_amount", "100.00")
	onInvoice(t, c, "POST", i.ID, "/cancellation", nil).AssertProp("invoice.status", "cancelled")
	onInvoice(t, c, "DELETE", i.ID, "/cancellation", nil).AssertProp("invoice.status", "paid").AssertProp("invoice.remaining", "0.00")
}

func TestCorrectionRequiresDistinctOriginal(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	i := s.create(t, nil)
	assertAPIError(s.api.PatchJSON(s.on(i.ID, ""), map[string]any{"document_type": "correction", "corrected_invoice_id": i.ID, "note": "Reason"}), http.StatusBadRequest, "CORRECTION_INVOICE_NOT_FOUND").AssertJSONCount("errors.corrected_invoice_id", 1)
	s.api.Get(s.on(i.ID, "")).AssertOK().AssertJSONPath("document_type", "invoice").AssertJSONPath("corrected_invoice_id", nil)
}

func TestCorrectionKeepsPartyAndCurrency(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	b := asseco(t, s.web)
	i := s.create(t, map[string]any{"lines": []any{line("X", "1", "1000", "0")}})
	form := invoiceForm(s.buyer.ID, map[string]any{
		"document_type": "correction", "corrected_invoice_id": i.ID, "note": "Reason", "lines": []any{line("X", "1", "-10", "0")},
	})
	path := s.path("/invoices")
	correction := s.api.PostJSON(path, form).AssertCreated().JSON[invoiceView]()
	for field, changes := range map[string]map[string]any{
		"contact_id": {"contact_id": b.ID},
		"currency":   {"currency": "EUR", "exchange_rate": "25"},
	} {
		t.Run(field, func(t *testing.T) {
			assertAPIError(s.api.PatchJSON(s.on(correction.ID, ""), changes), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED").AssertJSONCount("errors."+field, 1)
			invalid := maps.Clone(form)
			maps.Copy(invalid, changes)
			assertAPIError(s.api.PostJSON(path, invalid), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED").AssertJSONCount("errors."+field, 1)
		})
	}
	s.guest.AssertDatabaseCount("invoices", 2)
	s.api.Get(s.on(correction.ID, "")).AssertOK().AssertJSONPath("currency", "CZK").AssertJSONPath("contact_id", float64(s.buyer.ID))
}
