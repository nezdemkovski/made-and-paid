package reports

import (
	"testing"

	"github.com/invopop/gobl/num"
)

func TestMonthlyPrefillAdjustsLastYearsActuals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		pct  *num.Percentage
		want string
	}{
		{name: "plus 10 %, whole units", pct: ptr(num.MakePercentage(10, 2)), want: "1100.00"},
		{name: "never negative", pct: ptr(num.MakePercentage(-150, 2)), want: "0.00"},
		{name: "as it was without a percentage", want: "1000.40"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out := Monthly(MonthlyOptions{Year: 2025, IncomePct: tc.pct, Ledger: Ledger{Income: []Entry{ent("2025-01-10", "1000.40")}}})
			if s(out.Months[0].Income) != tc.want || s(out.Total.Income) != "1000.40" {
				t.Fatalf("month %v total %v", s(out.Months[0].Income), s(out.Total.Income))
			}
		})
	}
}

func TestMonthlyPrefillRoundsTheAdjustedAmountOnce(t *testing.T) {
	t.Parallel()
	out := Monthly(MonthlyOptions{Year: 2025, IncomePct: ptr(num.MakePercentage(495, 4)), Ledger: Ledger{Income: []Entry{ent("2025-01-10", "10.00")}}})
	if s(out.Months[0].Income) != "10.00" {
		t.Fatalf("10.00 plus 4.95 %% is 10.495, rounded once to %v", s(out.Months[0].Income))
	}
}
