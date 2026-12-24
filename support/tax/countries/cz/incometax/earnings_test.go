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

func TestFlatRateSharesKeepSubunitPrecisionWithoutOverflowingTheProduct(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		current, craft, other, expenses string
	}{
		{"2000000", "10000000000000", "0", "1600000.00"},
		{"2000000", "7500000000000", "2500000000000", "1400000.00"},
		{"10000000000000", "7500000000000", "2500000000000", "2400000.00"},
		{"0.01", "1", "2", "0.01"},
	} {
		in := baseEstimate()
		in.Income = []decimal.Money{m(tc.craft), m(tc.other)}
		in.CurrentIncome = []decimal.Money{m(tc.current)}
		in.Deductions.RateShares = []RateShare{{Rate: 80, Receipts: m(tc.craft)}, {Rate: 40, Receipts: m(tc.other)}}
		if got := s(estimate(t, in).Expenses); got != tc.expenses {
			t.Errorf("current income %s split by %s and %s: expenses %s, want %s", tc.current, tc.craft, tc.other, got, tc.expenses)
		}
	}
}

func TestMixedRatesRoundOnlyAfterCombiningFractionalAllowances(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Income = []decimal.Money{m("3")}
	in.CurrentIncome = []decimal.Money{m("0.05")}
	in.Deductions.RateShares = []RateShare{{Rate: 60, Receipts: m("2")}, {Rate: 30, Receipts: m("1")}}
	if got := s(estimate(t, in).Expenses); got != "0.03" {
		t.Fatalf("half of five cents: %s", got)
	}
}
