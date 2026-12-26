package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestGermanCorrectionReferencesTheOriginalInPrintAndStructuredOutput(t *testing.T) {
	s := newInvoicesAPI(t)
	client, account := s.web, s.account
	buyer := germanCompany(t, client, account)
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"vat_no": "DE123456788", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	original := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "issued_on": "2026-11-18", "lines": []any{line("Beratung", "10", "180", "19")}}))
	correction := issue(t, client, invoiceForm(buyer.ID, map[string]any{"document_type": "correction", "corrected_invoice_id": original.ID, "currency": "EUR", "issued_on": "2026-12-01", "language": "de", "theme": models.ThemeFern, "note": "Preisnachlass", "order_number": "PO-1", "lines": []any{line("Beratung", "-1", "180", "19")}}))
	originalPath := s.on(original.ID, "")
	s.api.PatchJSON(originalPath, map[string]any{"private_note": "Reviewed"}).AssertOK()
	for _, patch := range []map[string]any{{"number": "DE-E-17"}, {"issued_on": "2026-11-17"}} {
		assertAPIError(s.api.PatchJSON(originalPath, patch), 400, "INVOICE_HAS_CORRECTION")
	}
	s.api.Get(originalPath).AssertOK().AssertJSONPath("private_note", "Reviewed").
		AssertJSONPath("number", *original.Number).AssertJSONPath("issued_on", "2026-11-18")

	path := "/invoices/" + itoa(correction.ID)
	html := client.Get(path + "/html").AssertOK().Body
	for _, part := range []string{*original.Number, "18.11.2026", "Preisnachlass"} {
		if !strings.Contains(html, part) {
			t.Errorf("printed correction missing %q", part)
		}
	}
	xml := client.Get(path + "/exports/xrechnung").AssertOK().Body
	for _, part := range []string{">" + *original.Number + "<", "<cbc:IssueDate>2026-11-18</cbc:IssueDate>", "<cbc:CreditNoteTypeCode>381</cbc:CreditNoteTypeCode>", `<cbc:PayableAmount currencyID="EUR">214.20</cbc:PayableAmount>`} {
		if !strings.Contains(xml, part) {
			t.Errorf("credit note missing %q", part)
		}
	}

	s.api.Delete(s.on(correction.ID, "")).AssertNoContent()
	assertAPIError(s.api.PatchJSON(originalPath, map[string]any{"number": "DE-E-17"}), 400, "INVOICE_HAS_CORRECTION")
	s.api.Get(originalPath).AssertOK().AssertJSONPath("number", *original.Number)
}
