package incometax

import (
	"fmt"
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestContributionOverviewByFlatRateSideActivityAndPayments(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name             string
		rate, sideMonths int
		reduced          bool
		paid             [3]int
		want             [3]string
	}{
		{"30 percent without advances", 30, 0, false, [3]int{}, [3]string{
			"300822.00 0.00 -300822.00", "126435.00 0.00 -126435.00", "258949.00 0.00 -258949.00",
		}},
		{"40 percent with six side months", 40, 6, false, [3]int{1234, 567, 123}, [3]string{
			"268702.00 1234.00 -267468.00", "112935.00 567.00 -112368.00", "220125.00 123.00 -220002.00",
		}},
		{"60 percent with full year side activity", 60, 12, false, [3]int{100000, 1000, 0}, [3]string{
			"204462.00 100000.00 -104462.00", "85935.00 1000.00 -84935.00", "160125.00 0.00 -160125.00",
		}},
		{"80 percent with excess advances", 80, 0, true, [3]int{145000, 60000, 101000}, [3]string{
			"140222.00 145000.00 4778.00", "58935.00 60000.00 1065.00", "100125.00 101000.00 875.00",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			in := baseEstimate()
			in.FlatRate = &tc.rate
			in.ReducedSocialInsurance = tc.reduced
			in.Income = []decimal.Money{m("123.45"), m("1111.55"), m("9765.01"), m("39000"), m("2423109.75")}
			for month := 1; month <= 12; month++ {
				a := Advance{Month: month, SideActivity: month > 12-tc.sideMonths}
				if month == 12 {
					a.Social = decimal.NewMoney(decimal.Int(tc.paid[0]))
					a.Health = decimal.NewMoney(decimal.Int(tc.paid[1]))
					a.IncomeTax = decimal.NewMoney(decimal.Int(tc.paid[2]))
				}
				in.Advances = append(in.Advances, a)
			}
			e := estimate(t, in)
			for i, levy := range []country.Levy{country.LevySocial, country.LevyHealth, country.LevyIncomeTax} {
				row := rowOf(t, e, levy)
				want := tc.want[i]
				if got := s(row.Due, row.Paid, row.Difference); got != want {
					t.Errorf("%s: got %s, want %s (due, paid, difference)", levy, got, want)
				}
			}
		})
	}
}

func TestHealthAdvanceAndMonthlyMinimumAtLowProfit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		sideMonths   int
		income, want string
	}{
		{0, "0", "60056.00 39664.00 39164.00 0.00"},
		{1, "0", "55051.00 36358.00 35858.00 0.00"},
		{12, "80000", "0.00 5400.00 4900.00 0.00"},
	} {
		t.Run(fmt.Sprintf("%d side months", tc.sideMonths), func(t *testing.T) {
			t.Parallel()
			in := baseEstimate()
			in.AccountingType = SingleEntry
			in.Income = []decimal.Money{m(tc.income)}
			for month := 1; month <= 12; month++ {
				a := Advance{Month: month, SideActivity: month <= tc.sideMonths}
				if month == 1 {
					a.Health = m("500")
				}
				in.Advances = append(in.Advances, a)
			}
			e := estimate(t, in)
			health := rowOf(t, e, country.LevyHealth)
			if got := s(rowOf(t, e, country.LevySocial).Due, health.Due, health.Underpayment, rowOf(t, e, country.LevyIncomeTax).Due); got != tc.want {
				t.Errorf("%d side months: got %s, want %s", tc.sideMonths, got, tc.want)
			}
		})
	}
}

func TestContributionOverviewAfterForeignInvoiceReceipts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ income, want string }{
		{"2473109.76", "397182.00 166935.00 396949.00"},
		{"2474979.16", "397482.00 167062.00 397363.00"},
		{"2476107.64", "397664.00 167138.00 397639.00"},
	} {
		t.Run(tc.income, func(t *testing.T) {
			t.Parallel()
			in := baseEstimate()
			in.AccountingType = SingleEntry
			in.Income = []decimal.Money{m(tc.income)}
			e := estimate(t, in)
			if got := s(rowOf(t, e, country.LevySocial).Due, rowOf(t, e, country.LevyHealth).Due, rowOf(t, e, country.LevyIncomeTax).Due); got != tc.want {
				t.Errorf("income %s: got %s, want %s", tc.income, got, tc.want)
			}
		})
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
