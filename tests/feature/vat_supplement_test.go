package feature_test

import (
	"net/http"
	"testing"

	"app/models"
)

func TestVATSupplementAddsCustomsAmountsAndSignedAssetAdjustmentsExactlyOnce(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-20"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	path := "/vat-statements/2026/supplement"
	data := map[string]any{"period": "12m", "import_standard_base": "1000", "import_standard_tax": "210", "import_reduced_base": "500", "import_reduced_tax": "60", "vehicle_base": "2000", "vehicle_tax": "420", "additional_tax": "20", "customs_base": "500", "customs_claim": "105", "standard_base": "3000", "standard_claim": "630", "reduced_base": "500", "reduced_claim": "60", "correction": "-11", "asset_change": "-30"}
	submit(t, joined(client, account, models.RoleRead), http.MethodPut, path, data).AssertForbidden()
	client.AssertDatabaseCount("vat_supplements", 0)
	save := func() {
		submit(t, client, http.MethodPut, path, data).AssertRedirect("/vat-statements?year=2026").AssertValid()
	}
	save()
	save()
	periods := vatPeriods(client, "2026")
	if p := periods["12m"]; p.OutputVat != "710.00" || p.Deduction != "754.00" || p.ExcessDeduction != "44.00" || periods["4q"].Deduction != "0.00" {
		t.Fatal(p, periods["4q"])
	}
	xml := vatFile(t, client, "/vat-statements/2026/vat-return?period=12m", "DPH-2026-12.xml")
	checkFilingSchema(t, "dphdp3.xsd", xml)
	assertContains(t, xml, `dov_zb23="1000"`, `dan_dzb23="210"`, `dan_dzb5="60"`, `dan_pdop_nrg="420"`, `dov_cu="500"`, `odp_cu_nar="105"`, `odp_rez_nar="-11"`, `odp_sum_nar="784"`, `uprav_odp="-30"`, `dan_zocelk="710"`, `odp_zocelk="754"`, `dano_no="44"`)
	overview := zipped(t, client.Get("/vat-statements/2026/overview?period=12m").AssertOK().Body)
	assertContains(t, overview["xl/worksheets/sheet2.xml"], "Úprava odpočtu", "<v>754</v>")
	if got := vatPeriods(stranger(client), "2026")["12m"].Deduction; got != "0.00" {
		t.Fatal(got)
	}
	for k, v := range map[string]string{"period": "13m", "additional_tax": "100000000000000", "asset_change": "-10.5"} {
		saved := data[k]
		data[k] = v
		submit(t, client.From("/vat-statements?year=2026"), http.MethodPut, path, data).AssertRedirectBackWithErrors(k)
		data[k] = saved
		if got := vatPeriods(client, "2026")["12m"].Deduction; got != "754.00" {
			t.Fatal(got)
		}
	}
	data["clear"] = true
	save()
	client.AssertDatabaseCount("vat_supplements", 0)

	delete(data, "clear")
	data["period"] = "1m"
	client.TravelTo(day(t, "2027-02-10"))
	submit(t, client, http.MethodPut, "/vat-statements/2027/supplement", data).AssertRedirect("/vat-statements?year=2027").AssertValid()
	if p := vatPeriods(client, "2027")["1m"]; !p.CanSupplement || p.OutputVat != "710.00" || p.Deduction != "754.00" || p.ExcessDeduction != "44.00" {
		t.Fatal(p)
	}
	january := vatFile(t, client, "/vat-statements/2027/vat-return?period=1m", "DPH-2027-01.xml")
	checkFilingSchema(t, "dphdp3.xsd", january)
	assertContains(t, january, `mesic="1"`, `rok="2027"`, `dov_zb23="1000"`, `odp_rez_nar="-11"`, `uprav_odp="-30"`, `dan_zocelk="710"`, `odp_zocelk="754"`, `dano_no="44"`)

	client.TravelTo(day(t, "2028-02-10"))
	if vatPeriods(client, "2028")["1m"].CanSupplement {
		t.Fatal("2028 supplements are not verified")
	}
	submit(t, client.From("/vat-statements?year=2028"), http.MethodPut, "/vat-statements/2028/supplement", data).AssertRedirectBackWithErrors("period")
	client.AssertDatabaseCount("vat_supplements", 1)
}
