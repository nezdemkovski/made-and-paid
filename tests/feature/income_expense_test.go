package feature_test

import (
	"net/http"
	"testing"
)

func TestIncomeTaxUsesActualBusinessCostAcrossPartialPaymentsWithoutChangingCash(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	form := expenseForm(supplier.ID, map[string]any{"issued_on": "2025-12-01", "income_tax_cost": "600.01"})
	e := record(t, client, form)
	for _, payment := range []struct{ day, amount string }{{"2025-12-10", "500"}, {"2026-01-03", "500"}} {
		onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": payment.day, "amount": payment.amount}, "PAYMENT_RECORDED")
	}
	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "single_entry", "flat_rate": nil})).AssertValid()
	taxesPage(client, "?year=2025").LoadDeferredProps().AssertProp("estimate.expenses", "300.01")
	taxesPage(client, "?year=2026").LoadDeferredProps().AssertProp("estimate.expenses", "300.00")
	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "double_entry", "flat_rate": nil})).AssertValid()
	taxesPage(client, "?year=2025").LoadDeferredProps().AssertProp("estimate.expenses", "600.01")
	expensePage(client, e.ID).AssertProp("expense.total", "1000.00").AssertProp("expense.income_tax_cost", "600.01")
	client.Get("/expenses/"+itoa(e.ID)+"/edit").AssertProp("values.income_tax_cost", "600.01")
}

func TestPassengerCarAndOtherCapitalCostsDoNotBecomeCurrentExpenses(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	supplier := asseco(t, client)
	for index, form := range []map[string]any{
		{"vat_car_limit": true, "vat_deduction_percent": 40, "lines": []any{line("Car", "1", "3000000", "21")}},
		{"income_tax_cost": "0", "lines": []any{line("Machine", "1", "100000", "21")}},
		{"income_tax_cost": "600", "vat_deduction_percent": 40, "lines": []any{line("Calls", "1", "1000", "21")}},
	} {
		e := record(t, client, expenseForm(supplier.ID, form))
		onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-03", "amount": []string{"3630000", "121000", "1210"}[index]}, "PAYMENT_RECORDED")
	}
	for _, method := range []string{"single_entry", "double_entry"} {
		submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": method, "flat_rate": nil})).AssertValid()
		taxesPage(client, "?year=2026").LoadDeferredProps().AssertProp("estimate.expenses", "600.00")
	}
}

func TestIncomeTaxCostCannotExceedTheExpenseAfterDeductibleVAT(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	form := expenseForm(asseco(t, client).ID, map[string]any{"income_tax_cost": "1000.01", "lines": []any{line("Calls", "1", "1000", "21")}})
	submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertRedirectBackWithErrors("income_tax_cost")
	client.AssertDatabaseCount("expenses", 0)
	form["income_tax_cost"] = "1000"
	record(t, client, form)
}

func TestIncomeTaxCostRespectsBothBusinessUseAndTheMixedCoefficient(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	supplier := asseco(t, client)
	for _, reverse := range []bool{false, true} {
		fields := map[string]any{"vat_deduction_percent": 40, "vat_coefficient": 60, "lines": []any{line("Shared machine", "1", "1000", "21")}}
		paid := "1210"
		if reverse {
			fields["transferred_tax_liability"] = true
			fields["reverse_charge_code"] = "12"
			paid = "1000"
		}
		e := record(t, client, expenseForm(supplier.ID, fields))
		onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-03", "amount": paid}, "PAYMENT_RECORDED")
	}
	for _, method := range []string{"single_entry", "double_entry"} {
		submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": method, "flat_rate": nil})).AssertValid()
		taxesPage(client, "?year=2026").LoadDeferredProps().AssertProp("estimate.expenses", "2319.20")
	}
}

func TestPaidExpenseCostRoundsOnlyAfterMultiplyingTheFiveSixthsShare(t *testing.T) {
	client, _ := ownerClient(t)
	e := record(t, client, expenseForm(asseco(t, client).ID, map[string]any{
		"issued_on": "2025-12-01", "income_tax_cost": "3.03",
		"lines": []any{line("Service", "1", "6", "0")},
	}))
	for _, payment := range []struct{ day, amount string }{{"2025-12-10", "5"}, {"2026-01-03", "1"}} {
		onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": payment.day, "amount": payment.amount}, "PAYMENT_RECORDED")
	}
	submit(t, client, http.MethodPut, "/settings/taxes/profile", taxSettingsForm(map[string]any{"accounting_type": "single_entry", "flat_rate": nil})).AssertValid()
	taxesPage(client, "?year=2025").LoadDeferredProps().AssertProp("estimate.expenses", "2.53")
	taxesPage(client, "?year=2026").LoadDeferredProps().AssertProp("estimate.expenses", "0.50")
}
