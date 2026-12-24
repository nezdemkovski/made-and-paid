package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func taxesPage(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/settings/taxes" + query).AssertOK().AssertInertia("Taxes/Index")
}

func taxSettingsForm(overrides map[string]any) map[string]any {
	form := map[string]any{
		"accounting_type": "flat_rate", "flat_rate": 60, "oss_mode": "under_limit", "nationality": "CZ",
		"fiscal_year_start_month": 1, "tax_return_use_billing_details": true,
		"tax_return_details": map[string]any{}, "tax_preparer": map[string]any{},
	}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func advances(months ...map[string]any) map[string]any {
	list := []any{}
	for _, m := range months {
		list = append(list, m)
	}
	return map[string]any{"reduced_social_insurance": false, "advances": list}
}

func TestTheIncomeTaxEstimateOfAFlatRateYear(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2027-01-15"))
	buyer := asseco(t, client)
	inv := sell(t, client, buyer.ID, "2026-02-01", "1000000", nil)
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-02-10", "amount": "1000000"})
	unpaid := sell(t, client, buyer.ID, "2026-03-01", "5000", nil)
	buy(t, client, buyer.ID, "2026-03-01", "100000")

	submit(t, client, http.MethodPut, "/settings/taxes/2026/advances", advances(
		map[string]any{"month": 12, "social": "5005", "health": "3306", "income_tax": "0"},
		map[string]any{"month": 1, "social": "5005", "health": "0", "income_tax": "999"},
	)).AssertRedirect("/settings/taxes?year=2026").AssertFlash("toast.code", "TAX_ADVANCES_SAVED").
		AssertProp("taxYear.advances.0", map[string]any{"month": 1, "social": "5005", "health": "0", "income_tax": "0", "side_activity": false, "inactive": false, "insured_leave": false, "health_advance_waived": false, "outside_flat_tax": false, "pension_discount": false}).
		AssertProp("taxYear.advances.11.health", "3306").AssertProp("taxYear.advances.5.social", "0")
	submit(t, client, http.MethodPut, "/settings/taxes/2026/advances", advances(map[string]any{"month": 12, "social": "5005", "health": "3306", "income_tax": "0"}))

	page := taxesPage(client, "?year=2026").AssertDeferred("estimate").AssertPropMissing("estimate").LoadDeferredProps().
		AssertProp("estimate.income", "1000000.00").AssertProp("estimate.expenses", "600000.00").AssertProp("estimate.profit", "400000.00").
		AssertProp("estimate.applied_flat_rate", 60).AssertProp("estimate.side_activity", false).AssertProp("estimate.accounting_type", "flat_rate")
	page.AssertProp("estimate.rows", []any{
		map[string]any{"kind": "social", "due": "64240.00", "paid": "5005.00", "balance": "59235.00", "owed": true, "difference": "-59235.00", "underpayment": "59235.00", "underpaid": true},
		map[string]any{"kind": "health", "due": "39664.00", "paid": "3306.00", "balance": "36358.00", "owed": true, "difference": "-36358.00", "underpayment": "36358.00", "underpaid": true},
		map[string]any{"kind": "income_tax", "due": "29160.00", "paid": "0.00", "balance": "29160.00", "owed": true, "difference": "-29160.00", "underpayment": "29160.00", "underpaid": true},
	})

	onInvoice(t, client, http.MethodPost, unpaid.ID, "/payments", map[string]any{"paid_on": "2027-01-02", "amount": "5000"})
	taxesPage(client, "?year=2026").LoadDeferredProps().AssertProp("estimate.income", "1000000.00")
	foreign := stranger(client)
	submit(t, foreign, http.MethodPut, "/settings/taxes/2026/advances", advances(map[string]any{"month": 12, "social": "5005", "health": "0", "income_tax": "0"}))
	taxesPage(foreign, "?year=2026").LoadDeferredProps().AssertProp("estimate.income", "0.00").
		AssertProp("estimate.rows.0.balance", "55051.00").AssertProp("estimate.rows.0.owed", true).AssertProp("estimate.rows.0.underpaid", true).AssertProp("estimate.rows.0.difference", "-55051.00").
		AssertProp("estimate.rows.2.balance", "0.00").AssertProp("estimate.rows.2.owed", false).AssertProp("estimate.rows.2.difference", "0.00").
		AssertProp("estimate.rows.2.underpayment", "0.00").AssertProp("estimate.rows.2.underpaid", false)
	taxesPage(client, "?year=2026").AssertProp("taxYear.advances.11.health", "3306").LoadDeferredProps().AssertProp("estimate.rows.1.paid", "3306.00")
}

func TestHealthMinimumExemptionIsIndependentOfSecondaryActivity(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-01-15"))
	submit(t, client, http.MethodPut, "/settings/taxes/2025/advances", advances(map[string]any{
		"month": 1, "health": "500", "side_activity": true, "health_minimum": false,
	})).AssertRedirect("/settings/taxes?year=2025")
	taxesPage(client, "?year=2025").AssertProp("taxYear.advances.0.side_activity", true).LoadDeferredProps().
		AssertProp("estimate.rows.1.paid", "500.00").
		AssertProp("estimate.rows.1.underpayment", "34069.00")

	submit(t, client, http.MethodPut, "/settings/taxes/2025/advances", advances(map[string]any{
		"month": 1, "health": "500", "side_activity": true,
	})).AssertRedirect("/settings/taxes?year=2025")
	taxesPage(client, "?year=2025").LoadDeferredProps().
		AssertProp("estimate.rows.1.paid", "500.00").
		AssertProp("estimate.rows.1.underpayment", "37212.00")
}

func TestJanuarySideActivityWithHealthExemptionRemovesOneMonthOfBothMinimums(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	for _, tc := range []struct {
		side                        bool
		social, health, outstanding string
	}{
		{false, "60056.00", "39664.00", "39164.00"},
		{true, "55051.00", "36358.00", "35858.00"},
	} {
		submit(t, client, http.MethodPut, "/settings/taxes/2026/advances", advances(map[string]any{
			"month": 1, "health": "500", "side_activity": tc.side, "health_minimum": !tc.side,
		})).AssertRedirect("/settings/taxes?year=2026")
		taxesPage(client, "?year=2026").LoadDeferredProps().
			AssertProp("estimate.rows.0.due", tc.social).
			AssertProp("estimate.rows.1.due", tc.health).
			AssertProp("estimate.rows.1.paid", "500.00").
			AssertProp("estimate.rows.1.underpayment", tc.outstanding).
			AssertProp("estimate.rows.2.due", "0.00")
	}
}

func TestTaxOverviewUsesThePeriodToDate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-06-15"))
	buyer := asseco(t, client)
	inv := sell(t, client, buyer.ID, "2026-02-01", "1000000", nil)
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-06-16", "amount": "1000000"})
	submit(t, client, http.MethodPut, "/settings/taxes/2026/advances", advances(
		map[string]any{"month": 6, "health": "250", "side_activity": true, "health_minimum": false},
		map[string]any{"month": 12, "health": "3306"},
	)).AssertRedirect("/settings/taxes?year=2026")

	page := taxesPage(client, "?year=2026").LoadDeferredProps().
		AssertProp("estimate.income", "0.00").
		AssertProp("estimate.rows.1.due", "16527.00").
		AssertProp("estimate.rows.1.paid", "250.00").
		AssertProp("estimate.rows.1.difference", "-16277.00").
		AssertProp("estimate.rows.1.underpayment", "32802.00")
	dashboardPage(client, "").LoadDeferredProps().
		AssertProp("taxOverview", page.Prop[map[string]any]("estimate"))
}

func TestTheIncomeTaxEstimateUnderTheFlatTax(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-03-15"))
	buyer := asseco(t, client)
	inv := sell(t, client, buyer.ID, "2026-02-01", "100000", nil)
	onInvoice(t, client, http.MethodPost, inv.ID, "/paid", nil)
	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "flat_tax", "flat_rate": nil})).
		AssertRedirect("/settings/taxes/profile")

	taxesPage(client, "").LoadDeferredProps().
		AssertProp("estimate.profit", "100000.00").AssertProp("estimate.expenses", "0.00").AssertProp("estimate.applied_flat_rate", 60).
		AssertProp("estimate.rows.1.due", "9918.00").AssertProp("estimate.rows.2.due", "300.00").AssertProp("estimate.rows.2.underpayment", "1200.00")
}

func TestATaxYearCarriesItsMinimumsAndDiscounts(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))

	for _, tc := range []struct{ year, base, social, health, bonusIncome string }{
		{"2026", "17139.00", "5005.00", "3306.00", "134400.00"}, {"2025", "16295.00", "4759.00", "3143.00", "124800.00"},
		{"2027", "18083.00", "5281.00", "3488.00", "149400.00"},
	} {
		page := taxesPage(client, "?year="+tc.year).
			AssertProp("taxYear.details.constants.min_social_base", tc.base).AssertProp("taxYear.details.constants.min_social", tc.social).
			AssertProp("taxYear.details.constants.min_health", tc.health).AssertProp("taxYear.details.constants.basic_discount", "30840.00").
			AssertProp("taxYear.details.constants.child_benefits", []any{"15204.00", "22320.00", "27840.00"}).
			AssertProp("taxYear.details.constants.savings_cap", "48000.00").AssertProp("taxYear.details.constants.pension_threshold", "1700.00").
			AssertProp("taxYear.details.constants.child_bonus_income", tc.bonusIncome).AssertProp("taxYear.income_tax_months", []any{3, 6, 9, 12}).
			AssertProp("taxYear.details.student_credit", tc.year == "2027").AssertProp("taxYear.details.registration_credit", tc.year == "2027").
			AssertProp("taxYear.flat_rate", 60).AssertProp("taxYear.apply_basic_discount", true)
		if advances := page.Prop[[]any]("taxYear.advances"); len(advances) != 12 {
			t.Fatalf("advances %d", len(advances))
		}
	}
	taxesPage(client, "?year=2026").AssertProp("taxYear.details.constants.min_reduced_social_base", "12242.00").
		AssertProp("taxYear.details.social_prefill.0.normal", "5720.00").
		AssertProp("taxYear.details.social_prefill.5.normal", "5720.00").
		AssertProp("taxYear.details.social_prefill.6.normal", "5005.00").
		AssertProp("taxYear.details.social_prefill.6.reduced", "3575.00").
		AssertProp("taxYear.details.health_prefill.without_minimum", nil).AssertProp("taxYear.details.health_prefill.with_minimum", "3306.00").AssertProp("taxYear.years", []any{2025, 2026, 2027})
	taxesPage(client, "?year=2025").AssertProp("taxYear.details.constants.min_reduced_social_base", "11640.00").
		AssertProp("taxYear.details.social_prefill.0.reduced", "3399.00").AssertProp("taxYear.details.health_prefill.without_minimum", "3143.00")
	taxesPage(client, "?year=2027").AssertProp("taxYear.details.eet_off_bands", []any{"first"}).AssertProp("taxYear.details.social_prefill.11.normal", "5281.00").AssertProp("taxYear.details.social_prefill.11.reduced", "3772.00")
}

func TestTaxDeductionsKeepOnlyWhatCounts(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	form := map[string]any{
		"deductions": map[string]any{
			"gifts": []any{"1000", "0"}, "mortgages": []any{map[string]any{"amount": "0", "months": 12}, map[string]any{"amount": "50000", "months": 6, "acquired_after_2021": true}},
			"pension": []any{}, "life_insurance": []any{"12000"}, "long_term_care": []any{}, "investment": []any{},
		},
		"apply_basic_discount": false, "spouse_months": 6, "spouse_handicapped_months": 0,
		"children": []any{map[string]any{"months": 12, "handicapped": false}},
	}
	submit(t, client, http.MethodPut, "/settings/taxes/2026/deductions", form).AssertRedirect("/settings/taxes?tab=deductions&year=2026").AssertFlash("toast.code", "TAX_DEDUCTIONS_SAVED").
		AssertProp("taxYear.deductions.gifts", []any{"1000"}).
		AssertProp("taxYear.deductions.mortgages", []any{map[string]any{"amount": "50000", "months": 6, "acquired_after_2021": true}}).
		AssertProp("taxYear.deductions.life_insurance", []any{"12000"}).AssertProp("taxYear.apply_basic_discount", false).
		AssertProp("taxYear.spouse_months", 6).AssertProp("taxYear.children.0.months", 12)
	submit(t, client.From("/settings/taxes"), http.MethodPut, "/settings/taxes/2026/deductions", map[string]any{
		"deductions":    map[string]any{"gifts": []any{"-1"}, "mortgages": []any{map[string]any{"amount": "1", "months": 13}}},
		"spouse_months": 13, "children": []any{map[string]any{"months": -1}},
	}).AssertRedirectBackWithErrors("deductions.gifts.0", "deductions.mortgages.0.months", "spouse_months", "children.0.months")
	submit(t, client.From("/settings/taxes"), http.MethodPut, "/settings/taxes/2026/advances", advances(map[string]any{"month": 13, "social": "-1"})).
		AssertRedirectBackWithErrors("advances.0.month", "advances.0.social")

	foreign := stranger(client)
	submit(t, foreign, http.MethodPut, "/settings/taxes/2026/deductions", map[string]any{"deductions": map[string]any{"gifts": []any{"375"}}, "apply_basic_discount": true}).
		AssertRedirect("/settings/taxes?tab=deductions&year=2026").AssertProp("taxYear.deductions.gifts", []any{"375"})
	taxesPage(client, "?year=2026").AssertProp("taxYear.apply_basic_discount", false).AssertProp("taxYear.deductions.gifts", []any{"1000"})

	accountant := joined(client, account, models.RoleAccountant)
	submit(t, accountant, http.MethodPut, "/settings/taxes/2026/advances", advances(map[string]any{"month": 3, "social": "1", "health": "1", "income_tax": "1"})).
		AssertRedirect("/settings/taxes?year=2026")
	taxesPage(client, "?year=2026").AssertProp("taxYear.advances.2.income_tax", "1")

	reader := joined(client, account, models.RoleRead)
	taxesPage(reader, "?year=2026")
	submit(t, reader, http.MethodPut, "/settings/taxes/2026/advances", advances()).AssertForbidden()
}

func TestTaxSettingsAcceptOnlyTheLegalFlatRates(t *testing.T) {
	client, account := ownerClient(t)
	client.Get("/settings/taxes/profile").AssertOK().AssertInertia("Taxes/Settings").
		AssertProp("settings.accounting_type", "flat_rate").AssertProp("settings.flat_rate", 60).AssertProp("settings.nationality", "CZ").
		AssertProp("settings.tax_return_details", map[string]any{}).AssertProp("flatRates", []any{80, 60, 40, 30})

	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{
		"flat_rate": 40, "tax_office": "  Praha 1 ", "tax_return_details": map[string]any{"first_name": " Jan ", "last_name": ""},
		"tax_preparer": map[string]any{"phone": "123"},
	})).AssertRedirect("/settings/taxes/profile").AssertFlash("toast.code", "TAX_SETTINGS_SAVED").
		AssertProp("settings.flat_rate", 40).AssertProp("settings.tax_office", "Praha 1").
		AssertProp("settings.tax_return_details", map[string]any{"first_name": "Jan"}).AssertProp("settings.tax_preparer.phone", "123")
	submit(t, client.From("/settings/taxes/profile"), http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{
		"flat_rate": 50, "accounting_type": "cash", "fiscal_year_start_month": 13, "flat_tax_band": "fourth",
	})).AssertRedirectBackWithErrors("flat_rate", "accounting_type", "fiscal_year_start_month", "flat_tax_band")

	foreign := stranger(client)
	submit(t, foreign, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"flat_rate": 80})).AssertRedirect("/settings/taxes/profile")
	client.Get("/settings/taxes/profile").AssertProp("settings.flat_rate", 40)

	accountant := joined(client, account, models.RoleAccountant)
	submit(t, accountant, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"flat_rate": 30})).AssertRedirect("/settings/taxes/profile")
	client.Get("/settings/taxes/profile").AssertProp("settings.flat_rate", 30)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	client.ActingAs(&user).Get("/settings/taxes").AssertForbidden()
	client.ActingAs(&user).Get("/settings/taxes/profile").AssertForbidden()

	companyIn(t, client, account, "DE")
	assertErrorPage(client.Get("/settings/taxes"), http.StatusUnprocessableEntity)
}

func TestUnsupportedTaxYearsNeverUseAdjacentRates(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2028-01-15"))
	for _, year := range []int{2024, 2028} {
		y := itoa(int64(year))
		taxesPage(client, "?year="+y).AssertProp("taxYear.year", year).
			AssertProp("taxYear.years", []any{2025, 2026, 2027}).AssertPropMissing("taxYear.details").AssertPropMissing("estimate")
		assertFlashedError(submit(t, client, http.MethodPut, "/settings/taxes/"+y+"/advances", advances(map[string]any{"month": 1, "health": "500"})), "TAX_YEAR_UNSUPPORTED")
		assertFlashedError(submit(t, client, http.MethodPut, "/settings/taxes/"+y+"/deductions", map[string]any{}), "TAX_YEAR_UNSUPPORTED")
		client.AssertDatabaseMissing("tax_years", db.Values{"account_id": account.ID, "year": year})
	}
	dashboardPage(client, "").LoadDeferredProps().AssertProp("taxOverview", map[string]any{"year": 2028, "years": []any{2025, 2026, 2027}})
	taxesPage(client, "").AssertProp("taxYear.year", 2028).AssertPropMissing("taxYear.details")
	taxesPage(client, "?year=2027").AssertProp("taxYear.year", 2027).
		LoadDeferredProps().AssertProp("estimate.year", 2027).AssertProp("estimate.rows.2.kind", "income_tax")
}

func TestSpouseCreditMonthsShareOneYear(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	save := func(standard, disability int) *webtest.Response {
		return submit(t, client.From("/settings/taxes"), http.MethodPut, "/settings/taxes/2026/deductions", map[string]any{
			"apply_basic_discount": true, "spouse_months": standard, "spouse_handicapped_months": disability,
		})
	}
	save(11, 1).AssertRedirect("/settings/taxes?tab=deductions&year=2026")
	save(12, 1).AssertRedirectBackWithErrors("spouse_handicapped_months")
	taxesPage(client, "?year=2026").AssertProp("taxYear.spouse_months", 11).AssertProp("taxYear.spouse_handicapped_months", 1)
}

func TestJuneSideActivityUsesNetReceiptsAndOnlyAdvancesToDate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-06-15"))
	becomeVatPayer(t, client)
	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "single_entry", "flat_rate": nil})).AssertRedirect("/settings/taxes/profile")
	buyer := asseco(t, client)
	var months []map[string]any
	for month := 1; month <= 12; month++ {
		a := map[string]any{"month": month, "side_activity": true, "health_minimum": false}
		if month == 6 || month == 12 {
			a["social"] = "500"
		}
		months = append(months, a)
	}
	submit(t, client, http.MethodPut, "/settings/taxes/2026/advances", advances(months...)).AssertRedirect("/settings/taxes?year=2026")
	pay := func(amount string, fields, payment map[string]any) {
		t.Helper()
		i := sell(t, client, buyer.ID, "2026-06-01", amount, fields)
		payment["paid_on"] = "2026-06-10"
		onInvoice(t, client, http.MethodPost, i.ID, "/payments", payment)
	}
	pay("1000", map[string]any{"lines": []any{line("Service", "1", "1000", "21")}}, map[string]any{"amount": "1210"})
	pay("100", map[string]any{"currency": "EUR", "exchange_rate": "25"}, map[string]any{"amount": "100", "local_amount": "2500"})
	pay("55256.99", nil, map[string]any{"amount": "55256.99"})
	check := func(income, due, difference string) {
		t.Helper()
		page := taxesPage(client, "?year=2026").LoadDeferredProps().
			AssertProp("estimate.income", income).AssertProp("estimate.rows.0.due", due).
			AssertProp("estimate.rows.0.paid", "500.00").AssertProp("estimate.rows.0.difference", difference).
			AssertProp("estimate.rows.1.due", "3967.00").AssertProp("estimate.rows.2.due", "0.00")
		dashboardPage(client, "").LoadDeferredProps().AssertProp("taxOverview", page.Prop[map[string]any]("estimate"))
	}
	check("58756.99", "0.00", "500.00")
	pay("0.01", nil, map[string]any{"amount": "0.01"})
	check("58757.00", "9439.00", "-8939.00")
}

func TestGiftThresholdOnTaxPageAndDashboard(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-15"))
	buyer := asseco(t, client)
	inv := sell(t, client, buyer.ID, "2026-02-01", "100000", nil)
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-02-10", "amount": "100000"})
	for _, tc := range []struct{ second, due string }{{"300", "6000.00"}, {"300.01", "5865.00"}} {
		submit(t, client, http.MethodPut, "/settings/taxes/2026/deductions", map[string]any{"deductions": map[string]any{"gifts": []any{"500", tc.second}}, "apply_basic_discount": false}).AssertValid()
		page := taxesPage(client, "?year=2026").LoadDeferredProps().AssertProp("estimate.profit", "40000.00").AssertProp("estimate.rows.2.due", tc.due)
		dashboardPage(client, "").LoadDeferredProps().AssertProp("taxOverview", page.Prop[map[string]any]("estimate"))
	}
}

func TestOnlyNonDeductibleInputVatIsAnIncomeTaxExpense(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-15"))
	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "single_entry", "flat_rate": nil})).AssertRedirect("/settings/taxes/profile")
	supplier := asseco(t, client)
	income := sell(t, client, supplier.ID, "2026-02-02", "1000000", nil)
	onInvoice(t, client, http.MethodPost, income.ID, "/payments", map[string]any{"paid_on": "2026-02-10", "amount": "1000000"})
	pay := func(amount string, fields map[string]any) {
		t.Helper()
		form := expenseForm(supplier.ID, map[string]any{"issued_on": "2026-03-02", "lines": []any{line("Služba", "1", "100000", "21")}})
		for k, v := range fields {
			form[k] = v
		}
		e := record(t, client, form)
		onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-03-10", "amount": amount}, "PAYMENT_RECORDED")
	}
	check := func(expenses, profit, social, health, tax string) {
		t.Helper()
		taxesPage(client, "?year=2026").LoadDeferredProps().
			AssertProp("estimate.expenses", expenses).AssertProp("estimate.profit", profit).
			AssertProp("estimate.rows.0.due", social).AssertProp("estimate.rows.1.due", health).AssertProp("estimate.rows.2.due", tax)
	}
	pay("121000", nil)
	check("121000.00", "879000.00", "141168.00", "59333.00", "101010.00")

	saveCompany(t, client, map[string]any{"vat_mode": "identified_person"})
	pay("100000", map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "12"})
	check("242000.00", "758000.00", "121735.00", "51165.00", "82860.00")

	becomeVatPayer(t, client)
	pay("121000", nil)
	pay("121000", map[string]any{"vat_deduction_percent": 50})
	pay("100000", map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "12"})
	pay("100000", map[string]any{"transferred_tax_liability": true, "reverse_charge_code": "12", "vat_deduction_percent": 50})
	check("663000.00", "337000.00", "60056.00", "39664.00", "19710.00")

	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "double_entry", "flat_rate": nil})).AssertRedirect("/settings/taxes/profile")
	check("663000.00", "337000.00", "60056.00", "39664.00", "19710.00")
}
