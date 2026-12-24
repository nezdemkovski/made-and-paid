package feature_test

import (
	"net/http"
	"testing"
)

func TestGoodsCreditMovesOnlyTheEUStatementToTheBuyerNotificationPeriod(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-02-13"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	german := addContact(t, client, map[string]any{"name": "DE buyer", "country": "DE", "vat_no": "DE123456788"})
	goods := func(price string) map[string]any {
		item := line("Goods", "1", price, "0")
		item["vat_treatment"] = "intra-community"
		return item
	}
	sale := invoiceForm(german.ID, map[string]any{"issued_on": "2025-12-01", "lines": []any{goods("4000")}, "vat_supply_count": 5})
	original := issue(t, client, sale)
	sale["vat_adjustment_notified_on"] = "2026-01-02"
	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", sale).
		AssertRedirectBackWithErrors("vat_adjustment_notified_on").
		AssertInvalidMessage("vat_adjustment_notified_on", "The invoice does not allow this change.")
	correction := invoiceForm(german.ID, map[string]any{
		"issued_on":     "2025-12-31",
		"document_type": "correction", "corrected_invoice_id": original.ID, "note": "Discount",
		"lines": []any{goods("-200")}, "vat_adjustment_notified_on": "2101-01-01",
	})
	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", correction).
		AssertRedirectBackWithErrors("vat_adjustment_notified_on").
		AssertInvalidMessage("vat_adjustment_notified_on", "The invoice does not allow this change.")
	client.AssertDatabaseCount("invoices", 1)
	correction["vat_adjustment_notified_on"] = "2026-01-02"
	credit := issue(t, client, correction)
	path := "/invoices/" + itoa(credit.ID)
	correction["vat_adjustment_notified_on"] = "1989-12-31"
	submit(t, client.From(path+"/edit"), http.MethodPut, path, correction).
		AssertRedirectBackWithErrors("vat_adjustment_notified_on").
		AssertInvalidMessage("vat_adjustment_notified_on", "The invoice does not allow this change.")
	dec := vatPeriods(client, "2025")["12m"]
	jan := vatPeriods(client, "2026")["1m"]
	if dec.Documents != 2 || !dec.HasRecapitulative || jan.Documents != 0 || !jan.HasRecapitulative {
		t.Errorf("December %+v January %+v", dec, jan)
	}
	ret := vatFile(t, client, "/vat-statements/2025/vat-return?period=12m", "DPH-2025-12.xml")
	assertContains(t, ret, `dod_zb="3800"`)
	before := vatFile(t, client, "/vat-statements/2025/recapitulative-statement?period=12m", "SH-2025-12.xml")
	assertContains(t, before, `k_pln_eu="0" pln_pocet="5" pln_hodnota="4000"`)
	after := vatFile(t, client, "/vat-statements/2026/recapitulative-statement?period=1m", "SH-2026-01.xml")
	assertContains(t, after, `k_pln_eu="0" pln_pocet="1" pln_hodnota="-200"`)
	checkFilingSchema(t, "dphshv.xsd", after)
}
