package incometax

import (
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestFlatRateExpenses(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, income, expenses, profit, dues string
	}{
		{name: "60 % of the income", income: "1000000", expenses: "600000.00", profit: "400000.00", dues: "64240.00 39664.00 29160.00"},
		{name: "capped at 1 200 000", income: "3000000", expenses: "1200000.00", profit: "1800000.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			in := baseEstimate()
			in.Income = []decimal.Money{m(tc.income)}
			e := estimate(t, in)
			if s(e.Expenses, e.Profit) != tc.expenses+" "+tc.profit {
				t.Fatal(s(e.Expenses, e.Profit))
			}
			if dues := s(rowOf(t, e, country.LevySocial).Due, rowOf(t, e, country.LevyHealth).Due, rowOf(t, e, country.LevyIncomeTax).Due); tc.dues != "" && dues != tc.dues {
				t.Fatal(dues)
			}
		})
	}
}

func TestCurrentExpensesSeparateFromAnnualForecast(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType = SingleEntry
	in.Income = []decimal.Money{m("100000")}
	in.Expenses = []decimal.Money{m("25000")}
	for _, tc := range []struct {
		expenses []decimal.Money
		want     string
	}{
		{nil, "25000.00 75000.00"},
		{[]decimal.Money{}, "0.00 100000.00"},
		{[]decimal.Money{m("10000"), m("2000.50")}, "12000.50 87999.50"},
	} {
		in.CurrentExpenses = tc.expenses
		e := estimate(t, in)
		if got := s(e.Expenses, e.Profit); got != tc.want {
			t.Errorf("expenses and profit %s, want %s", got, tc.want)
		}
	}
}
