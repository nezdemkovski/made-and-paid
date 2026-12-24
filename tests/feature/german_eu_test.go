package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestGermanIntraCommunityGoodsNeedSellerVATIDAtIssueAndActivation(t *testing.T) {
	s := newInvoicesAPI(t)
	germanCompany(t, s.web, s.account)
	seller := db.Table("companies").WhereEq("account_id", s.account.ID)
	if _, err := seller.Update(s.web.Context(), db.Values{"vat_no": "DE123456788", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	buyer := addContact(t, s.web, map[string]any{"country": "AT", "name": "Kunde", "vat_no": "ATU12345675", "city": "Wien", "street": "Ring 2", "zip": "1010"})
	item := line("Lamp", "1", "100", "0")
	item["vat_treatment"] = "intra-community"
	fields := map[string]any{"currency": "EUR", "lines": []any{item}}
	form := invoiceForm(buyer.ID, fields)
	s.api.PostJSON(s.path("/invoices"), form).AssertCreated().AssertJSONPath("total", "100.00")
	northern := addContact(t, s.web, map[string]any{"country": "GB", "name": "Belfast", "vat_no": "XI123456782", "city": "Belfast", "street": "Road 2", "zip": "BT1 1AA"})
	s.api.PostJSON(s.path("/invoices"), invoiceForm(northern.ID, fields)).AssertCreated().AssertJSONPath("total", "100.00")
	export := line("Export", "1", "75", "0")
	export["vat_treatment"] = "export"
	mixed := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{item, export}})
	lookUpOnForm(s.web, "/invoices/create", "preview", mixed).AssertProp("preview.supply_note", "exempt_mixed_goods")
	issued(t, s.web, mixed).AssertProp("invoice.supply_note", "exempt_mixed_goods").AssertProp("invoice.total", "175.00")
	schedule := recurringForm(buyer.ID, fields)
	saveGenerator(t, s.web, schedule)
	if _, err := db.Table("companies").WhereEq("account_id", s.account.ID).Update(s.web.Context(), db.Values{"vat_no": nil}); err != nil {
		t.Fatal(err)
	}
	assertAPIError(s.api.PostJSON(s.path("/invoices"), form), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	s.guest.AssertDatabaseCount("invoices", 3)
	assertFlashedError(submit(t, s.web.From("/generators/create"), http.MethodPost, "/generators", schedule).AssertRedirect("/generators/create"), "INVOICE_STATE_UNCHANGED")
	s.guest.AssertDatabaseCount("generators", 1)
}
