package feature_test

import (
	"net/http"
	"testing"
)

func TestSplitVATOnce(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2026-11-20"))
	becomeVatPayer(t, c)
	b := asseco(t, c)
	p := proforma(t, c, b, "tax_document", []any{line("X", "1", "100", "21")})
	onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": "2026-10-15", "amount": "121"})
	taxesPage(c, "?year=2026").LoadDeferredProps().AssertProp("estimate.income", "100.00")
	docs := related(t, c, p.ID, "tax_document")
	if len(docs) != 1 {
		t.Fatal(docs)
	}
	i := issue(t, c, invoiceForm(b.ID, map[string]any{"tax_document_ids": docs, "issued_on": "2026-10-31", "lines": []any{line("X", "1", "200", "21")}}))
	onInvoice(t, c, "POST", i.ID, "/payments", map[string]any{"paid_on": "2026-11-01", "amount": "121"}).AssertProp("invoice.payable", "121.00")
	taxesPage(c, "?year=2026").LoadDeferredProps().AssertProp("estimate.income", "200.00")
	for _, month := range []string{"10", "11"} {
		c.Get("/reports/period?year=2026&no="+month+"&basis=paid&vat=without_vat").AssertOK().AssertProp("period.totals.income", "100.00")
	}
	for mode, want := range map[string]string{"without_vat": "200.00", "vat_only": "42.00", "with_vat": "242.00"} {
		reportPage(c, "?year=2026&basis=paid&vat="+mode).AssertProp("report.totals.income", want)
	}
}

func TestDraftTaxDocumentCannotSettle(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	d := s.create(t, map[string]any{"draft": true, "document_type": "tax_document"})
	assertAPIError(s.api.PostJSON(s.path("/invoices"), invoiceForm(s.buyer.ID, map[string]any{"tax_document_ids": []int64{d.ID}})), http.StatusBadRequest, "TAX_DOCUMENT_NOT_FOUND")
	s.guest.AssertDatabaseCount("invoices", 1)
}

func TestProformaIsClaimedOnce(t *testing.T) {
	s := newInvoicesAPI(t)
	c := s.web
	b := asseco(t, c)
	lines := []any{line("X", "1", "5000", "0")}
	p := proforma(t, c, b, "final_invoice_paid", lines)
	onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "5000"})
	ids := related(t, c, p.ID, "invoice")
	if len(ids) != 1 {
		t.Fatalf("expected one final invoice, got %v", ids)
	}
	invoicePage(c, ids[0]).AssertProp("invoice.payable", "0.00")
	res := s.api.PostJSON(s.path("/invoices"), invoiceForm(b.ID, map[string]any{"proforma_id": p.ID, "lines": lines}))
	res.AssertCreated().AssertJSONPath("advances_total", "0.00")
}

func TestTaxDocumentCannotExceedPayment(t *testing.T) {
	s := newInvoicesAPI(t)
	c := s.web
	becomeVatPayer(t, c)
	b := asseco(t, c)
	p := proforma(t, c, b, "tax_document", []any{line("X", "1", "100", "21")})
	onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "121"})
	d := related(t, c, p.ID, "tax_document")[0]
	s.api.PatchJSON(s.on(d, ""), map[string]any{"private_note": "Reviewed"}).AssertOK().AssertJSONPath("total", "121.00")
	assertAPIError(s.api.PatchJSON(s.on(d, ""), map[string]any{"lines": []any{line("X", "1", "242", "21")}}), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	i := issue(t, c, invoiceForm(b.ID, map[string]any{"tax_document_ids": []int64{d}, "issued_on": "2024-10-31", "lines": []any{line("X", "1", "200", "21")}}))
	invoicePage(c, i.ID).AssertProp("invoice.payable", "121.00")
}

func TestRefundAnExcessAdvanceOnce(t *testing.T) {
	s := newInvoicesAPI(t)
	c := s.web
	buyer := asseco(t, c)
	p := proforma(t, c, buyer, "none", []any{line("Deposit", "1", "120", "0")})
	onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "120"}).AssertProp("invoice.paid_amount", "120.00")
	i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"proforma_id": p.ID, "issued_on": "2024-10-31", "lines": []any{line("Work", "1", "100", "0")}}))
	path := s.on(i.ID, "")
	s.api.Get(path).AssertOK().AssertJSONPath("payable", "-20.00").AssertJSONPath("remaining", "-20.00").
		AssertJSONPath("overpayment", "0.00").AssertJSONPath("remaining_local", "-20.00")
	extra := issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2024-10-31", "lines": []any{line("Books", "1", "100", "0")}}))
	onInvoice(t, c, "POST", extra.ID, "/payments", map[string]any{"paid_on": "2024-11-01", "amount": "101"}).AssertProp("invoice.overpayment", "1.00")
	invoiceList(c, "?paid_amount=more").AssertProp("invoices.total", 1).AssertProp("invoices.data.0.id", extra.ID)
	refund := map[string]any{"paid_on": "2024-11-01", "amount": "-20"}
	s.api.PostJSON(path+"/payments", refund).AssertCreated()
	assertAPIError(s.api.PostJSON(path+"/payments", refund), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	s.api.Get(path).AssertOK().AssertJSONPath("paid_amount", "-20.00").AssertJSONPath("remaining", "0.00").AssertJSONCount("payments", 1)
}
