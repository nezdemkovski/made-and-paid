package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestGermanExportCanBillADomesticCustomerButCannotChargeVAT(t *testing.T) {
	s := newInvoicesAPI(t)
	buyer := germanCompany(t, s.web, s.account)
	if _, err := db.Table("companies").WhereEq("account_id", s.account.ID).Update(s.web.Context(), db.Values{"vat_no": "DE123456788", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	item := line("Lamp", "1", "100", "0")
	item["vat_treatment"] = models.VatExport
	form := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "issued_on": "2026-12-01", "lines": []any{item}})
	s.api.PostJSON(s.path("/invoices"), form).AssertCreated().AssertJSONPath("total", "100.00").AssertJSONPath("lines.0.vat_treatment", "export")
	item["vat_rate"] = "19"
	assertAPIError(s.api.PostJSON(s.path("/invoices"), form), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	s.guest.AssertDatabaseCount("invoices", 1)
}
