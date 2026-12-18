package reports

import (
	"testing"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

func TestRecurringTotalsRoundOnceAfterSumming(t *testing.T) {
	t.Parallel()
	totals := RecurringTotals([]RecurringPlan{
		{Net: []num.Amount{decimal.Mul(decimal.MustParse("10.01"), decimal.MustParse("24.335"))}, Gross: []num.Amount{decimal.Mul(decimal.MustParse("12.11"), decimal.MustParse("24.335"))}, Counts: map[string]int{"year": 3, "2026-12": 1}},
		{Net: []num.Amount{decimal.MustParse("0.33"), decimal.MustParse("0.34")}, Gross: []num.Amount{decimal.MustParse("0.40"), decimal.MustParse("0.41")}, Counts: map[string]int{"year": 2}},
	}, decimal.MoneyScale)
	if len(totals) != 2 || totals[0].Key != "2026-12" || totals[1].Key != "year" {
		t.Fatalf("keys %+v", totals)
	}
	month, year := totals[0], totals[1]
	if month.Count != 1 || month.Net.String() != "243.59" || month.Gross.String() != "294.70" {
		t.Errorf("month %+v", month)
	}
	if year.Count != 5 || year.Net.String() != "732.12" || year.Gross.String() != "885.71" {
		t.Errorf("year %+v", year)
	}
}

func TestRecurringTotalsRoundHalfAwayFromZero(t *testing.T) {
	t.Parallel()
	totals := RecurringTotals([]RecurringPlan{
		{Net: []num.Amount{decimal.MustParse("0.005")}, Gross: []num.Amount{decimal.MustParse("-0.005")}, Counts: map[string]int{"year": 1}},
	}, decimal.MoneyScale)
	if totals[0].Net.String() != "0.01" || totals[0].Gross.String() != "-0.01" {
		t.Errorf("got %+v", totals[0])
	}
}
