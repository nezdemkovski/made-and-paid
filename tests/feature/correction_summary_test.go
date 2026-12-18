package feature_test

import "testing"

func TestCorrectionSummarySkipsCancelledCorrectionsUntilReinstated(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	original := s.create(t, map[string]any{"lines": []any{line("Work", "1", "1000", "0")}})
	correct := func(price string) invoiceView {
		return s.create(t, map[string]any{
			"document_type": "correction", "corrected_invoice_id": original.ID, "note": "Discount",
			"lines": []any{line("Discount", "1", price, "0")},
		})
	}
	first := correct("-10")
	cancel := s.on(first.ID, "/cancellation")
	s.api.PostJSON(cancel, nil).AssertOK().AssertJSONPath("status", "cancelled")
	second := correct("-20")
	invoicePage(s.web, second.ID).AssertProp("invoice.correction_summary.after.total", "980.00")
	s.api.Delete(cancel).AssertOK()
	invoicePage(s.web, second.ID).AssertProp("invoice.correction_summary.after.total", "970.00")
}
