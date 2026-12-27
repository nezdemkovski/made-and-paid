package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/models"
)

func TestDATEVCorrectionKeepsOriginalReferenceWhenTheOriginalChangesDuringRendering(t *testing.T) {
	c, a := ownerClient(t)
	buyer := germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	original := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "number": "DE-ORIGINAL", "issued_on": "2026-10-12", "lines": []any{line("Design", "1", "180", "19")}}))
	issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Typing", "1", "75", "19")}}))
	credit := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "document_type": "correction", "corrected_invoice_id": original.ID, "note": "Discount", "lines": []any{line("Discount", "1", "-10", "19")}}))
	var renders int
	pdfs := httpclienttest.New(c).Respond(gotenbergConvert, httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		renders++
		if renders == 1 {
			if _, err := db.Table("invoices").WhereEq("id", original.ID).Update(c.Context(), db.Values{"number": "DE-REVISED"}); err != nil {
				t.Fatal(err)
			}
		}
		return httpclienttest.Text("%PDF-1.7 fake")
	})).PreventStrayRequests()
	files := zipped(t, c.WithHeader("X-Account-ID", itoa(a.ID)).Get("/reports/accounting/datev?year=2026&month=11&chart=SKR03&advisor=1234&client=1").AssertOK().Body)
	for _, file := range []string{"EXTF_Buchungsstapel.csv", "reconciliation.json"} {
		if !strings.Contains(files[file], *original.Number) || strings.Contains(files[file], "DE-REVISED") {
			t.Errorf("original reference changed in %s", file)
		}
	}
	pdfs.AssertSentCount(2)
	pdfs.AssertSent(func(req *httpclienttest.Request) bool {
		html := string(req.Files[0].Contents)
		return strings.Contains(html, *credit.Number) && strings.Contains(html, *original.Number) && !strings.Contains(html, "DE-REVISED")
	})
}
