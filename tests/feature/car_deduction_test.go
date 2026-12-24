package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/support/reportquery"
	"app/support/tax/decimal"
	"app/support/tax/reports"
	"app/tests"
)

func TestSelectedPassengerCarCapBeforeBusinessUse(t *testing.T) {
	ctx := tests.New(t).Context()
	if _, err := db.Exec(ctx, `create temporary table car on commit drop as
 select 1 as id, date '2026-03-01' as issued_on, true as vat_payer, true as vat_car_limit, null::integer as vat_coefficient,
 false as transferred_tax_liability, 3630000::numeric as total_local,
 630000::numeric as vat_total_local, 40 as vat_deduction_percent`); err != nil {
		t.Fatal(err)
	}
	scope := reportquery.Scope{Span: reports.MonthlyWindow(2026)}
	rows, err := scope.Expenses(db.Table("car as e"), models.ReportIssued, reportquery.WithoutDeductibleVAT).Get[struct {
		Amount string `db:"amount"`
	}](ctx)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows %v, err %v", rows, err)
	}
	if decimal.MustParse(rows[0].Amount).Compare(decimal.MustParse("3462000")) != 0 {
		t.Errorf("gross less deductible VAT for qualifying fixed asset: got %s, want 3462000.00", rows[0].Amount)
	}
}

func TestCarDeductionIsStoredAndAgreesAcrossBothVATFilings(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	form := expenseForm(asseco(t, client).ID, map[string]any{"original_number": "CAR", "vat_car_limit": true, "vat_deduction_percent": 40, "lines": []any{line("Car", "1", "3000000", "21")}})
	supplier := form["contact_id"]
	delete(form, "contact_id")
	submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertRedirectBackWithErrors("vat_car_limit")
	client.AssertDatabaseCount("expenses", 0)
	form["contact_id"] = supplier
	form["taxable_fulfillment_due"] = "2027-01-01"
	submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertRedirectBackWithErrors("vat_car_limit")
	client.AssertDatabaseCount("expenses", 0)
	form["taxable_fulfillment_due"] = "2026-11-02"
	expense := record(t, client, form)
	expensePage(client, expense.ID).AssertProp("expense.vat_car_limit", true).AssertProp("expense.total", "3630000.00")
	client.Get("/expenses/"+itoa(expense.ID)+"/edit").AssertOK().AssertProp("values.vat_car_limit", true)
	control := vatFile(t, client, "/vat-statements/2026/control-statement?period=11m", "KH-2026-11.xml")
	assertContains(t, control, `c_evid_dd="CAR" dppd="02.11.2026" zakl_dane1="1200000.00" dan1="168000.00" pomer="A"`)
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=11m", "DPH-2026-11.xml")
	checkFilingSchema(t, "dphdp3.xsd", ret)
	assertContains(t, ret, `pln23="1200000"`, `odp_tuz23_nar="168000"`, `nar_maj="1200000"`, `od_maj="168000"`, `odp_sum_nar="168000"`)
}

func TestMixedActivityDeductionKeepsTheCoefficientSeparateFromPrivateUse(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	form := expenseForm(asseco(t, client).ID, map[string]any{"original_number": "MIX", "vat_coefficient": 60, "lines": []any{line("Shared office", "1", "1000", "21")}})
	expense := record(t, client, form)
	client.Get("/expenses/"+itoa(expense.ID)+"/edit").AssertOK().AssertProp("values.vat_coefficient", 60)
	ret := vatFile(t, client, "/vat-statements/2026/vat-return?period=11m", "DPH-2026-11.xml")
	checkFilingSchema(t, "dphdp3.xsd", ret)
	assertContains(t, ret, `pln23="1000"`, `odp_tuz23="210"`, `odp_sum_kr="210"`, `koef_p20_nov="60"`, `odp_uprav_kf="126"`, `odp_zocelk="126"`, `dano_no="126"`)
	overview := zipped(t, client.Get("/vat-statements/2026/overview?period=11m").AssertOK().Body)
	assertContains(t, overview["xl/worksheets/sheet2.xml"], "Krácený odpočet celkem", "<v>126</v>")
	if got := vatPeriods(client, "2026")["11m"].Deduction; got != "126.00" {
		t.Fatal(got)
	}
	form["vat_coefficient"] = 101
	submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertRedirectBackWithErrors("vat_coefficient")
	client.AssertDatabaseCount("expenses", 1)
	form["vat_coefficient"] = 95
	form["original_number"] = "SECOND"
	another := record(t, client, form)
	expensePage(client, another.ID).AssertProp("expense.vat_coefficient", 100)
	for _, kind := range []string{"overview", "vat-return"} {
		client.Get("/vat-statements/2026/" + kind + "?period=11m").AssertStatus(http.StatusUnprocessableEntity)
	}
}

func TestCarCommissioningMovesOnlyLine47AcrossYears(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-03-01"))
	becomeVatPayer(t, client)
	setFilingTaxOffice(t, client)
	form := expenseForm(asseco(t, client).ID, map[string]any{"issued_on": "2025-12-10", "taxable_fulfillment_due": "2025-12-10", "received_on": "2025-12-11", "original_number": "CAR-47", "vat_car_limit": true, "vat_deduction_percent": 40, "vat_car_used_on": "2026-01-03", "lines": []any{line("Car", "1", "3000000", "21")}})
	expense := record(t, client, form)
	client.Get("/expenses/"+itoa(expense.ID)+"/edit").AssertOK().AssertProp("values.vat_car_used_on", "2026-01-03")
	purchase := vatFile(t, client, "/vat-statements/2025/vat-return?period=12m", "DPH-2025-12.xml")
	checkFilingSchema(t, "dphdp3.xsd", purchase)
	assertContains(t, purchase, `odp_tuz23_nar="168000"`, `odp_sum_nar="168000"`)
	if strings.Contains(purchase, "nar_maj=") {
		t.Fatal(purchase)
	}
	january := vatFile(t, client, "/vat-statements/2026/vat-return?period=1m", "DPH-2026-01.xml")
	checkFilingSchema(t, "dphdp3.xsd", january)
	assertContains(t, january, `nar_maj="1200000"`, `od_maj="168000"`, `trans="A"`)
	if strings.Contains(january, "odp_sum_nar=") || strings.Contains(january, "dano_no=") {
		t.Fatal(january)
	}
	assertContains(t, vatFile(t, client, "/vat-statements/2026/vat-return?period=1q&quarterly_confirmed=true", "DPH-2026-Q1.xml"), `od_maj="168000"`)
	assertContains(t, vatFile(t, client, "/vat-statements/2025/control-statement?period=12m", "KH-2025-12.xml"), `c_evid_dd="CAR-47"`)
	if kh := vatFile(t, client, "/vat-statements/2026/control-statement?period=1m", "KH-2026-01.xml"); strings.Contains(kh, "CAR-47") {
		t.Fatal(kh)
	}
	if xml := vatFile(t, client, "/vat-statements/2026/vat-return?period=2m", "DPH-2026-02.xml"); strings.Contains(xml, "nar_maj=") {
		t.Fatal(xml)
	}
	form["original_number"] = "CAR-INVALID"
	for _, tc := range []struct {
		on     string
		marked bool
	}{{"2025-12-09", true}, {"2027-01-01", true}, {"2026-01-03", false}} {
		form["vat_car_used_on"] = tc.on
		form["vat_car_limit"] = tc.marked
		submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertRedirectBackWithErrors("vat_car_used_on")
		client.AssertDatabaseCount("expenses", 1)
	}
}
