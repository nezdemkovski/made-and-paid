package incometax

import (
	"fmt"
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestChildBonusNeedsSixMinimumWagesOfIncome(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year     int
		income   string
		basic    bool
		children int
		want     string
	}{
		{2025, "124800", true, 1, "-15204.00"},
		{2025, "124799", true, 1, "0.00"},
		{2026, "134400", true, 1, "-15204.00"},
		{2026, "134399", true, 1, "0.00"},
		{2027, "149400", false, 2, "-15114.00"},
		{2027, "149399", false, 2, "0.00"},
	} {
		in := baseEstimate()
		in.Year, in.ApplyBasicDiscount, in.Income = tc.year, tc.basic, []decimal.Money{m(tc.income)}
		if tc.children == 2 {
			in.AccountingType = SingleEntry
		}
		for range tc.children {
			in.Children = append(in.Children, Child{Months: 12})
		}
		if got := s(rowOf(t, estimate(t, in), country.LevyIncomeTax).Due); got != tc.want {
			t.Errorf("%d, income %s: income tax %s, want %s", tc.year, tc.income, got, tc.want)
		}
	}
}

func TestChildBonusUnder100IsNotPaid(t *testing.T) {
	t.Parallel()
	p := Person{Year: 2026, ApplyBasicDiscount: true, Children: []Child{{Months: 12}}}
	for _, tc := range []struct{ base, want string }{{"306200", "-114.00"}, {"306300", "0.00"}} {
		if got := incomeTax(d(tc.base), d("1000000"), p, 12, decimal.Zero()); got.String() != tc.want {
			t.Errorf("base %s: %s, want %s", tc.base, got, tc.want)
		}
	}
}

func TestOnlyTheExcessOverTheYearThresholdUsesTheHigherRate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year       int
		base, want string
	}{
		{2025, "1676100", "251419.00"},
		{2026, "1762800", "264420.00"},
		{2026, "1762900", "264443.00"},
		{2027, "1859900", "278988.00"},
	} {
		in := baseEstimate()
		in.Year, in.AccountingType, in.ApplyBasicDiscount = tc.year, SingleEntry, false
		in.Income = []decimal.Money{m(tc.base)}
		tax := rowOf(t, estimate(t, in), country.LevyIncomeTax)
		if got := s(tax.Due); got != tc.want {
			t.Errorf("%d on %s: tax %s, want %s", tc.year, tc.base, got, tc.want)
		}
	}
}

func TestFourthChildUsesThirdBandAndDoublesOnlyEligibleMonths(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType = SingleEntry
	in.Income = []decimal.Money{m("1000000")}
	in.Children = []Child{{Months: 12}, {Months: 12}, {Months: 12}, {Months: 3, Handicapped: true}}
	tax := rowOf(t, estimate(t, in), country.LevyIncomeTax)
	if got := s(tax.Due); got != "39876.00" {
		t.Errorf("tax after four child credits %s, want 39876.00", got)
	}
}

func TestSpouseCreditUsesSeparateStandardAndDisabilityMonths(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		standard, disability int
		want                 string
	}{
		{0, 0, "396949.00"}, {0, 1, "392809.00"}, {1, 1, "390739.00"},
	} {
		t.Run(fmt.Sprintf("%d standard and %d disability months", tc.standard, tc.disability), func(t *testing.T) {
			t.Parallel()
			in := baseEstimate()
			in.AccountingType = SingleEntry
			in.Income = []decimal.Money{m("2473109.76")}
			in.SpouseMonths, in.SpouseHandicappedMonths = tc.standard, tc.disability
			row := rowOf(t, estimate(t, in), country.LevyIncomeTax)
			if got := s(row.Due); got != tc.want {
				t.Errorf("%+v got %s", tc, got)
			}
		})
	}
}

func TestChildBonusAtExactlyOneHundredNeedsAnElapsedMonth(t *testing.T) {
	t.Parallel()
	p := Person{Year: 2026, Children: []Child{{Months: 10}}}
	for _, tc := range []struct {
		months int
		want   string
	}{{0, "0.00"}, {12, "-100.00"}} {
		got := incomeTax(d("83800"), d("134400"), p, tc.months, decimal.Zero())
		if got.String() != tc.want {
			t.Errorf("%d months, tax 12570 less child credit 12670: got %s, want %s", tc.months, got, tc.want)
		}
	}
}
