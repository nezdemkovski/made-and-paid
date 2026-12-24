package feature_test

import (
	"net/http"
	"testing"

	"app/models"
)

func TestVATYearEndSettlementAffectsOnlyTheSelectedFinalReturn(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-20"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	path := "/vat-statements/2026/settlement"
	data := map[string]any{"period": "12m", "coefficient": "70", "previous_base": "210", "previous_claim": "126", "adjustment": "-3"}
	submit(t, joined(client, account, models.RoleRead), http.MethodPut, path, data).AssertForbidden()
	client.AssertDatabaseCount("vat_settlements", 0)
	save := func() {
		submit(t, client, http.MethodPut, path, data).AssertRedirect("/vat-statements?year=2026").AssertValid()
	}
	save()
	save()
	periods := vatPeriods(client, "2026")
	if periods["12m"].ExcessDeduction != "18.00" || periods["4q"].Deduction != "0.00" || periods["11m"].Deduction != "0.00" {
		t.Fatal(periods["12m"], periods["4q"])
	}
	xml := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	checkFilingSchema(t, "dphdp3.xsd", xml)
	assertContains(t, xml, `koef_p20_vypor="70"`, `vypor_odp="18"`, `odp_zocelk="18"`, `dano_no="18"`)
	overview := zipped(t, client.Get("/vat-statements/2026/overview?period=12m").AssertOK().Body)
	assertContains(t, overview["xl/worksheets/sheet2.xml"], "Vypořádání odpočtu", "<v>18</v>")
	if got := vatPeriods(stranger(client), "2026")["12m"].Deduction; got != "0.00" {
		t.Fatal(got)
	}
	for k, v := range map[string]string{"period": "11m", "coefficient": "101", "previous_claim": "10.5"} {
		saved := data[k]
		data[k] = v
		submit(t, client.From("/vat-statements?year=2026"), http.MethodPut, path, data).AssertRedirectBackWithErrors(k)
		data[k] = saved
		if got := vatPeriods(client, "2026")["12m"].Deduction; got != "18.00" {
			t.Fatal(got)
		}
	}
	data["coefficient"] = "0"
	save()
	assertContains(t, vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml"), `koef_p20_vypor="0"`, `vypor_odp="-129"`, `dano_da="129"`)
	form := expenseForm(asseco(t, client).ID, map[string]any{"issued_on": "2026-11-12", "received_on": "2026-11-12", "original_number": "MIX", "vat_coefficient": 60, "lines": []any{line("Shared office", "1", "1000", "21")}})
	expense := record(t, client, form)
	data["coefficient"], data["adjustment"] = "75", "0"
	save()
	periods = vatPeriods(client, "2026")
	if periods["11m"].Deduction != "126.00" || periods["12m"].ExcessDeduction != "32.00" || periods["4q"].Deduction != "126.00" {
		t.Fatal(periods["11m"], periods["12m"], periods["4q"])
	}
	client.Get("/expenses/"+itoa(expense.ID)+"/edit").AssertOK().AssertProp("values.vat_coefficient", 60)
	assertContains(t, vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml"), `koef_p20_vypor="75"`, `vypor_odp="32"`)
	data["clear"] = true
	save()
	client.AssertDatabaseCount("vat_settlements", 0)
}
