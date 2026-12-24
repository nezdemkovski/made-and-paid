package incometax

import (
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestJuneSideActivityThresholdAndPayments(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ profit, want string }{
		{"58756.99", "0.00 500.00 500.00"},
		{"58757", "9439.00 500.00 -8939.00"},
	} {
		in := baseEstimate()
		in.Months, in.AccountingType = 6, SingleEntry
		in.Income = []decimal.Money{m(tc.profit)}
		for month := 1; month <= 12; month++ {
			a := Advance{Month: month, SideActivity: true}
			if month == 6 || month == 12 {
				a.Social = m("500")
			}
			in.Advances = append(in.Advances, a)
		}
		e := estimate(t, in)
		row := rowOf(t, e, country.LevySocial)
		if got := s(row.Due, row.Paid, row.Difference); got != tc.want {
			t.Errorf("profit %s: got %s, want %s", tc.profit, got, tc.want)
		}
		if got := s(rowOf(t, e, country.LevyIncomeTax).Due); got != "0.00" {
			t.Errorf("profit %s: income tax %s", tc.profit, got)
		}
	}
}

func TestInsuranceRulesFor2027(t *testing.T) {
	t.Parallel()
	minimum := minimums(2027)
	if got := s(minimum.Social, *minimum.ReducedSocial, minimum.Health); got != "5281.00 3772.00 3488.00" {
		t.Fatal(got)
	}
	if got := taxBase(d("100000"), Deductions{Gifts: []decimal.Money{m("25000")}}, 2027); got.String() != "85000" {
		t.Fatal(got)
	}
	in := baseEstimate()
	in.Year, in.AccountingType, in.Months, in.EETOff = 2027, FlatTax, 1, true
	e := estimate(t, in)
	if got := s(rowOf(t, e, country.LevySocial).Due, rowOf(t, e, country.LevyHealth).Due, rowOf(t, e, country.LevyIncomeTax).Due); got != "6073.00 3488.00 1500.00" {
		t.Fatal(got)
	}
}
