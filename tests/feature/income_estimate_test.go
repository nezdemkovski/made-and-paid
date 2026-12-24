package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/webtest"
)

func TestIncomeTaxUsesDeclaredActivitySharesWagesAndCalendarMonths(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := sell(t, client, buyer.ID, "2026-02-01", "200000", nil)
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-02-03", "amount": "200000"})
	deductions := map[string]any{"rate_shares": []any{map[string]any{"rate": 80, "receipts": "100000"}}, "employment_income": "40000", "other_base": "100000", "mortgages": []any{
		map[string]any{"amount": "60000", "acquired_after_2021": true, "paid_months": []int{1, 2, 3, 4, 5, 6}},
		map[string]any{"amount": "60000", "acquired_after_2021": true, "paid_months": []int{7, 8, 9, 10, 11, 12}},
	}}
	save := func() *webtest.Response {
		return submit(t, client.From("/settings/taxes"), http.MethodPut, "/settings/taxes/2026/deductions", map[string]any{"deductions": deductions, "apply_basic_discount": false})
	}
	save().AssertValid()
	check := func() {
		t.Helper()
		taxesPage(client, "?year=2026").AssertProp("taxYear.deductions.mortgages.1.months", 6).AssertProp("taxYear.deductions.rate_shares.0.receipts", "100000").LoadDeferredProps().AssertProp("estimate.mixed_rates", true).AssertProp("estimate.expenses", "140000.00").AssertProp("estimate.profit", "60000.00").AssertProp("estimate.rows.2.due", "12000.00")
	}
	check()
	deductions["rate_shares"] = []any{map[string]any{"rate": 80, "receipts": "100000"}, map[string]any{"rate": 80, "receipts": "1"}}
	save().AssertRedirectBackWithErrors("deductions.rate_shares")
	check()
	deductions["rate_shares"] = []any{map[string]any{"rate": 80, "receipts": "100000"}}
	deductions["employment_income"] = "40000.001"
	save().AssertRedirectBackWithErrors("deductions.employment_income")
	check()
	deductions["employment_income"] = "40000"
	deductions["mortgages"].([]any)[1].(map[string]any)["paid_months"] = []int{7, 7}
	save().AssertRedirectBackWithErrors("deductions.mortgages.1.paid_months.1")
	check()
	loan := deductions["mortgages"].([]any)[1].(map[string]any)
	delete(loan, "paid_months")
	loan["months"] = 6
	save().AssertRedirectBackWithErrors("deductions.mortgages")
	check()
}

func TestAprilFlatTaxEntryCreditsNonQuarterPayments(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "flat_tax", "flat_rate": nil})).AssertValid()
	submit(t, client, http.MethodPut, "/settings/taxes/2025/advances", advances(map[string]any{"month": 1, "outside_flat_tax": true}, map[string]any{"month": 2, "outside_flat_tax": true}, map[string]any{"month": 3, "outside_flat_tax": true}, map[string]any{"month": 4, "income_tax": "100"})).AssertValid()
	taxesPage(client, "?year=2025").AssertProp("taxYear.income_tax_months.3", 4).AssertProp("taxYear.advances.3.income_tax", "100").LoadDeferredProps().AssertProp("estimate.rows.0.due", "49257.00").AssertProp("estimate.rows.1.due", "28287.00").AssertProp("estimate.rows.2.due", "900.00").AssertProp("estimate.rows.2.underpayment", "800.00")
}

func TestFullMonthHealthExemptionAndClaimedPensionDiscountReachTheEstimate(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPut, "/settings/taxes/2026/advances", advances(map[string]any{"month": 2, "insured_leave": true, "health_minimum": false, "health_advance_waived": true}, map[string]any{"month": 3, "pension_discount": true})).AssertValid()
	taxesPage(client, "?year=2026").AssertProp("taxYear.advances.1.health_minimum", false).AssertProp("taxYear.advances.1.health_advance_waived", true).LoadDeferredProps().AssertProp("estimate.rows.1.due", "36358.00").AssertProp("estimate.rows.0.due", "54029.00")
	save := func(base string) *webtest.Response {
		return submit(t, client.From("/settings/taxes"), http.MethodPut, "/settings/taxes/2026/deductions", map[string]any{"deductions": map[string]any{"chosen_social_base": base}})
	}
	save("240000").AssertValid()
	save("240000.01").AssertRedirectBackWithErrors("deductions.chosen_social_base")
	taxesPage(client, "?year=2026").AssertProp("taxYear.deductions.chosen_social_base", "240000").LoadDeferredProps().AssertProp("estimate.rows.0.due", "68780.00")
}

func TestFirstMandatorySaleAndStudentPreschoolClaimsReachThe2027Estimate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2027-12-10"))
	buyer := asseco(t, client)
	inv := sell(t, client, buyer.ID, "2027-02-01", "1250000", nil)
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2027-02-03", "amount": "1250000"})
	submit(t, client, http.MethodPut, "/settings/taxes/2027/deductions", map[string]any{"apply_basic_discount": true, "deductions": map[string]any{"registration_credit": true, "student_months": 6, "preschool": []string{"30000", "1000"}}}).AssertValid()
	taxesPage(client, "?year=2027").AssertProp("taxYear.deductions.registration_credit", true).LoadDeferredProps().AssertProp("estimate.rows.2.due", "11250.00")
}

func TestSignedAccrualAdjustmentsMoveIncomeAndExpenseAcrossYears(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "double_entry", "flat_rate": nil})).AssertValid()
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-01-05", "1000", nil)
	record(t, client, expenseForm(buyer.ID, map[string]any{"issued_on": "2026-01-05", "lines": []any{line("Service", "1", "200", "0")}}))
	for _, tc := range []struct{ year, income, expense, profit string }{{"2025", "1000", "200", "800.00"}, {"2026", "-1000", "-200", "0.00"}} {
		submit(t, client, http.MethodPut, "/settings/taxes/"+tc.year+"/deductions", map[string]any{"deductions": map[string]any{"accrual_adjustment": tc.income, "expense_adjustment": tc.expense}}).AssertValid()
		taxesPage(client, "?year="+tc.year).AssertProp("taxYear.deductions.accrual_adjustment", tc.income).AssertProp("taxYear.deductions.expense_adjustment", tc.expense).LoadDeferredProps().AssertProp("estimate.profit", tc.profit)
	}
}

func TestForeignCashCorrectionsChangeTaxAmountsOnly(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	inv := sell(t, client, supplier.ID, "2026-03-01", "40", map[string]any{"currency": "EUR", "exchange_rate": "25"})
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-03-02", "amount": "40", "local_amount": "980"})
	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "single_entry", "flat_rate": nil})).AssertValid()
	taxesPage(client, "?year=2026").LoadDeferredProps().AssertProp("estimate.income", "980.00")
	submit(t, client, http.MethodPut, "/settings/taxes/2026/deductions", map[string]any{"deductions": map[string]any{"fx_income_adjustment": "20", "fx_method": "daily"}}).AssertValid()
	taxesPage(client, "?year=2026").LoadDeferredProps().AssertProp("estimate.income", "1000.00")
	invoicePage(client, inv.ID).AssertProp("invoice.payments.0.local_amount", "980.00")
}

func TestIncomeTaxAdjustmentsStartInTheDeclaredMonth(t *testing.T) {
	client, _ := ownerClient(t)
	for _, tc := range []struct{ profile, field string }{{"single_entry", "fx_income_adjustment"}, {"double_entry", "accrual_adjustment"}} {
		client.TravelTo(day(t, "2026-03-31"))
		submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": tc.profile, "flat_rate": nil})).AssertValid()
		body := map[string]any{"adjustment_month": 4, tc.field: "1000"}
		if tc.profile == "single_entry" {
			body["fx_method"] = "uniform"
		}
		save := func() *webtest.Response {
			return submit(t, client.From("/settings/taxes"), http.MethodPut, "/settings/taxes/2026/deductions", map[string]any{"deductions": body})
		}
		save().AssertValid()
		taxesPage(client, "?year=2026").LoadDeferredProps().AssertProp("estimate.income", "0.00")
		body["adjustment_month"] = 13
		save().AssertRedirectBackWithErrors("deductions.adjustment_month")
		body["adjustment_month"] = 4
		if tc.profile == "single_entry" {
			body["fx_method"] = ""
			save().AssertRedirectBackWithErrors("deductions.fx_method")
			body["fx_method"] = "mixed"
			save().AssertRedirectBackWithErrors("deductions.fx_method")
			taxesPage(client, "?year=2026").AssertProp("taxYear.deductions.fx_method", "uniform")
		}
		client.TravelTo(day(t, "2026-04-01"))
		taxesPage(client, "?year=2026").AssertProp("taxYear.deductions.adjustment_month", 4).LoadDeferredProps().AssertProp("estimate.income", "1000.00")
	}
}
