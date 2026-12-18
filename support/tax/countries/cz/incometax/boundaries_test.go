package incometax

import (
	"slices"
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestSocialMinimumAndSideProfit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		profit  string
		reduced bool
		side    int
		due     string
	}{
		{"0", true, 0, "42896.00"},
		{"240000", false, 6, "49300.00"},
	} {
		in := baseEstimate()
		in.AccountingType = SingleEntry
		in.Income = []decimal.Money{m(tc.profit)}
		in.ReducedSocialInsurance = tc.reduced
		for month := 1; month <= tc.side; month++ {
			in.Advances = append(in.Advances, Advance{Month: month, SideActivity: true})
		}
		social := rowOf(t, estimate(t, in), country.LevySocial)
		if got := s(social.Due); got != tc.due {
			t.Errorf("profit %s, reduced %t, %d side months: social %s, want %s", tc.profit, tc.reduced, tc.side, got, tc.due)
		}
	}
}

func TestQuarterlyAdvanceMonths(t *testing.T) {
	t.Parallel()
	if got := TaxAdvanceMonths(); !slices.Equal(got, []int{3, 6, 9, 12}) {
		t.Errorf("quarter ends %v", got)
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

func TestOnlyActiveSideMonthsQualifyForSideActivity(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		inactive, side int
		want           bool
	}{{12, 0, false}, {0, 1, false}, {11, 1, true}, {0, 12, true}} {
		in := baseEstimate()
		for month := 1; month <= 12; month++ {
			in.Advances = append(in.Advances, Advance{Month: month, Inactive: month <= tc.inactive, SideActivity: month > 12-tc.side})
		}
		if got := estimate(t, in).SideActivity; got != tc.want {
			t.Errorf("%d inactive, %d side months: got %t", tc.inactive, tc.side, got)
		}
	}
}
