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
	form := invoiceForm(buyer.ID, map[string]any{"draft": true, "document_type": "correction", "corrected_invoice_id": original.ID, "currency": "EUR", "issued_on": "2026-12-01", "language": "de", "theme": models.ThemeFern, "note": "Preisnachlass", "order_number": "PO-1", "lines": []any{line("Beratung", "-1", "180", "19")}})
	draft := issue(t, client, form)
	s.api.PatchJSON(s.on(draft.ID, ""), map[string]any{"document_type": "invoice"}).AssertOK().
		AssertJSONPath("draft", true).AssertJSONPath("document_type", "invoice").AssertJSONPath("corrected_invoice_id", nil)

	form["draft"] = false
	correction := issue(t, client, form)
	originalPath := s.on(original.ID, "")
	correctionPath := s.on(correction.ID, "")
	assertAPIError(s.api.PatchJSON(correctionPath, map[string]any{"document_type": "invoice"}), 400, "INVOICE_STATE_UNCHANGED").
		AssertJSONCount("errors.document_type", 1)
	s.api.Get(correctionPath).AssertOK().AssertJSONPath("document_type", "correction").
		AssertJSONPath("corrected_invoice_id", float64(original.ID))
	assertEvents(t, invoicePage(client, correction.ID).Prop[[]eventView]("events"), "invoice_created")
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

	if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"name": "New buyer", "country": "US", "city": "Boston"}); err != nil {
		t.Fatal(err)
	}
	assertContains(t, client.Get(path+"/html").AssertOK().Body, "Kunde AG", "München", *original.Number, "18.11.2026")
	assertContains(t, client.Get(path+"/exports/xrechnung").AssertOK().Body, "Kunde AG", "München", ">"+*original.Number+"<", `<cbc:PayableAmount currencyID="EUR">214.20</cbc:PayableAmount>`)

	s.api.Delete(correctionPath).AssertNoContent()
	assertAPIError(s.api.PatchJSON(originalPath, map[string]any{"number": "DE-E-17"}), 400, "INVOICE_HAS_CORRECTION")
	s.api.Get(originalPath).AssertOK().AssertJSONPath("number", *original.Number)
}
