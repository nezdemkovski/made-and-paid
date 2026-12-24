package feature_test

import (
	"net/http"
	"testing"

	"app/models"
)

func TestTravellerRefundChangesOnlyTheClaimPeriodAndItsQuarter(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-20"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	sell(t, client, asseco(t, client).ID, "2026-11-02", "10000", map[string]any{"lines": []any{line("Goods", "1", "10000", "21")}})
	save := func(month int, amount string) {
		submit(t, client, http.MethodPut, "/vat-statements/2026/traveller-refunds", map[string]any{"month": month, "amount": amount}).AssertRedirect("/vat-statements?year=2026").AssertValid()
	}
	save(11, "420.49")
	save(11, "420.49")
	save(12, "420.49")
	periods := vatPeriods(client, "2026")
	if periods["11m"].OwnTax != "1680.00" || periods["12m"].ExcessDeduction != "420.00" || periods["4q"].OutputVat != "1259.00" || periods["3q"].OutputVat != "0.00" {
		t.Fatalf("November %+v December %+v Q4 %+v", periods["11m"], periods["12m"], periods["4q"])
	}
	xml := vatFile(t, client, "/vat-statements/2026/vat-return?period=11m", "DPH-2026-11.xml")
	checkFilingSchema(t, "dphdp3.xsd", xml)
	assertContains(t, xml, `<Veta6 dan_vrac="420" dan_zocelk="1680" dano_da="1680"/>`)
	refundOnly := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	checkFilingSchema(t, "dphdp3.xsd", refundOnly)
	assertContains(t, refundOnly, `dan_vrac="420"`, `dan_zocelk="-420"`, `dano_no="420"`)
	assertContains(t, vatFile(t, client, "/vat-statements/2026/vat-return?period=4q&quarterly_confirmed=true", "DPH-2026-Q4.xml"), `dan_vrac="841"`, `dan_zocelk="1259"`)
	overview := zipped(t, client.Get("/vat-statements/2026/overview?period=11m").AssertOK().Body)
	assertContains(t, overview["xl/worksheets/sheet2.xml"], "Vrácení daně cestujícím", "<v>420</v>", "<v>1680</v>")
	if got := vatPeriods(stranger(client), "2026")["4q"].Result; got != "0.00" {
		t.Fatal(got)
	}
	save(11, "0")
	if got := vatPeriods(client, "2026")["11m"].OwnTax; got != "2100.00" {
		t.Fatal(got)
	}
}

func TestTravellerRefundRejectsNegativeOverpreciseAndFutureClaims(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-15"))
	becomeVatPayer(t, client)
	for _, tc := range []struct {
		month         int
		amount, field string
	}{{11, "-1", "amount"}, {11, "2.001", "amount"}, {12, "420", "month"}} {
		submit(t, client.From("/vat-statements?year=2026"), http.MethodPut, "/vat-statements/2026/traveller-refunds", map[string]any{"month": tc.month, "amount": tc.amount}).AssertRedirectBackWithErrors(tc.field)
		client.AssertDatabaseCount("vat_traveller_refunds", 0)
	}
}

func TestTravellerRefundRequiresPayerAndWriteAccess(t *testing.T) {
	client, account := ownerClient(t)
	payload := map[string]any{"month": 11, "amount": "420"}
	path := "/vat-statements/2026/traveller-refunds"
	submit(t, client.From("/vat-statements?year=2026"), http.MethodPut, path, payload).AssertRedirectBackWithErrors("month")
	client.AssertDatabaseCount("vat_traveller_refunds", 0)
	becomeVatPayer(t, client)
	reader := joined(client, account, models.RoleRead)
	submit(t, reader, http.MethodPut, path, payload).AssertForbidden()
	client.AssertDatabaseCount("vat_traveller_refunds", 0)
}
