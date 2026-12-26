package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestGermanCorrectionReferencesTheOriginalInPrintAndStructuredOutput(t *testing.T) {
	client, account := ownerClient(t)
	buyer := germanCompany(t, client, account)
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"vat_no": "DE123456788", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	original := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "issued_on": "2026-11-18", "lines": []any{line("Beratung", "10", "180", "19")}}))
	correction := issue(t, client, invoiceForm(buyer.ID, map[string]any{"document_type": "correction", "corrected_invoice_id": original.ID, "currency": "EUR", "issued_on": "2026-12-01", "language": "de", "theme": models.ThemeFern, "note": "Preisnachlass", "order_number": "PO-1", "lines": []any{line("Beratung", "-1", "180", "19")}}))
	path := "/invoices/" + itoa(correction.ID)
	html := client.Get(path + "/html").AssertOK().Body
	for _, part := range []string{*original.Number, "18.11.2026", "Preisnachlass"} {
		if !strings.Contains(html, part) {
			t.Errorf("printed correction missing %q", part)
		}
	}
	xml := client.Get(path + "/exports/xrechnung").AssertOK().Body
	for _, part := range []string{">" + *original.Number + "<", "<cbc:CreditNoteTypeCode>381</cbc:CreditNoteTypeCode>", `<cbc:PayableAmount currencyID="EUR">214.20</cbc:PayableAmount>`} {
		if !strings.Contains(xml, part) {
			t.Errorf("credit note missing %q", part)
		}
	}
}
