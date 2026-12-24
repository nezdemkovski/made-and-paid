package incometax

import (
	"errors"
	"slices"
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestSocialAdvancePeriods2026(t *testing.T) {
	t.Parallel()
	info, _ := Year(2026)
	periods := info.SocialAdvancePeriods
	if len(periods) != 2 || periods[0].FromMonth != 1 || periods[1].FromMonth != 7 ||
		s(periods[0].Normal, periods[1].Normal, periods[0].Reduced, periods[1].Reduced) != "5720.00 5005.00 3575.00 3575.00" {
		t.Fatal(periods)
	}
}

func TestYearSchedulesMatchTheirSources(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year                                   int
		social, reduced, health                string
		sideReduction, sideMinimum, highRate   string
		flatTax, bonusIncome, pensionThreshold string
	}{
		{2025, "16295.00 4759.00", "11640.00 3399.00", "23278.50 3143.00", "9312", "5122", "1676052", "5473 3143", "124800", "1700"},
		{2026, "17139.00 5005.00", "12242.00 3575.00", "24483.50 3306.00", "9794", "5387", "1762812", "5756 3306", "134400", "1700"},
		{2027, "18083.00 5281.00", "12916.00 3772.00", "25831.50 3488.00", "10333", "5683", "1859868", "6073 3488", "149400", "1700"},
	} {
		c, mm := constants[tc.year], minimums(tc.year)
		derived := []string{
			s(mm.SocialBase, mm.Social), s(*mm.ReducedSocialBase, *mm.ReducedSocial), s(mm.HealthBase, mm.Health),
			decimal.Ceil(decimal.Div(c.SideActivityThreshold, decimal.Int(12))).String(),
			decimal.Ceil(decimal.Mul(c.AverageWage, d("0.11"))).String(),
			decimal.Mul(c.AverageWage, decimal.Int(36)).Rescale(0).String(),
			decimal.Ceil(decimal.Mul(decimal.Ceil(decimal.Mul(mm.SocialBase.Amount, d("1.15"))), c.SocialRate)).String() + " " + mm.Health.Amount.Rescale(0).String(),
			decimal.Mul(c.MinimumWage, decimal.Int(6)).Rescale(0).String(), c.PensionStateSupportThreshold.String(),
		}
		stated := []string{
			c.SideThresholdReduction.String(), c.SideMinimumBase.String(), c.HighRateThreshold.String(),
			c.FlatTax[FirstBand][0].String() + " " + c.FlatTax[FirstBand][1].String(),
		}
		want := []string{tc.social, tc.reduced, tc.health, tc.sideReduction, tc.sideMinimum, tc.highRate, tc.flatTax, tc.bonusIncome, tc.pensionThreshold}
		for i, w := range want {
			if derived[i] != w {
				t.Errorf("%d: derived %s, want %s", tc.year, derived[i], w)
			}
			if j := i - 3; j >= 0 && j < len(stated) && stated[j] != w {
				t.Errorf("%d: schedule %s, want %s", tc.year, stated[j], w)
			}
		}
	}
}

func TestSupportedYearsRequireAnExactSchedule(t *testing.T) {
	t.Parallel()
	if got := Years(); !slices.Equal(got, []int{2025, 2026, 2027}) {
		t.Fatalf("unexpected schedules: %v", got)
	}
	for _, year := range Years() {
		if !Supported(year) {
			t.Errorf("listed year %d is unsupported", year)
		}
	}
	for _, year := range []int{2024, 2028} {
		if _, ok := Year(year); ok || Supported(year) {
			t.Errorf("unexpected schedule for %d", year)
		}
		in := baseEstimate()
		in.Year = year
		got, err := EstimateYear(in)
		var input *country.InputError
		if !errors.As(err, &input) || input.Location != "year" || input.Value != year || len(got.Rows) != 0 {
			t.Errorf("year %d: unexpected result %+v, error %v", year, got, err)
		}
	}
}

func TestQuarterlyAdvanceMonths(t *testing.T) {
	t.Parallel()
	if got := TaxAdvanceMonths(); !slices.Equal(got, []int{3, 6, 9, 12}) {
		t.Errorf("quarter ends %v", got)
	}
}

func TestYearsWithoutASocialRateChangeUseTheJanuaryMinimumAllYear(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year int
		want string
	}{{2025, "4759.00 3399.00"}, {2027, "5281.00 3772.00"}} {
		info, ok := Year(tc.year)
		if !ok || len(info.SocialAdvancePeriods) != 1 {
			t.Fatalf("%d: expected one social advance period, got %+v", tc.year, info.SocialAdvancePeriods)
		}
		p := info.SocialAdvancePeriods[0]
		if p.FromMonth != 1 || s(p.Normal, p.Reduced) != tc.want {
			t.Errorf("%d: January advances %+v, want %s", tc.year, p, tc.want)
		}
	}
}
