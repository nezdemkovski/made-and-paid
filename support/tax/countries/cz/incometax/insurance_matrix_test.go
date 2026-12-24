package incometax

import (
	"strconv"
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestSecondaryInsuranceStartsAtTheAdjustedThresholdForEachYear(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year, months, threshold int
		due                     string
	}{
		{2025, 1, 9304, "1496.00"},
		{2025, 6, 55864, "8974.00"},
		{2025, 12, 111736, "17948.00"},
		{2026, 1, 9787, "1574.00"},
		{2026, 6, 58757, "9439.00"},
		{2026, 12, 117521, "18877.00"},
		{2027, 1, 10328, "1660.00"},
		{2027, 6, 61993, "9957.00"},
		{2027, 12, 123991, "19914.00"},
	} {
		in := baseEstimate()
		in.Year, in.AccountingType = tc.year, SingleEntry
		for month := 1; month <= 12; month++ {
			in.Advances = append(in.Advances, Advance{Month: month, SideActivity: true, Inactive: month > tc.months})
		}
		for _, boundary := range []struct {
			profit int
			want   string
		}{{tc.threshold - 1, "0.00"}, {tc.threshold, tc.due}} {
			in.Income = []decimal.Money{m(strconv.Itoa(boundary.profit))}
			got := rowOf(t, estimate(t, in), country.LevySocial)
			if s(got.Due) != boundary.want {
				t.Errorf("%d, %d secondary months, profit %d: social %s, want %s", tc.year, tc.months, boundary.profit, s(got.Due), boundary.want)
			}
		}
	}
}

func TestMixedActivityAppliesTheSecondaryThresholdToItsShareOfProfit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		secondary int
		profit    string
		voluntary bool
		want      string
	}{
		{6, "117512", false, "30028.00"},
		{6, "117512", true, "39466.00"},
		{6, "117513.98", false, "30028.00"},
		{6, "117514", false, "39466.00"},
		{6, "117516", false, "39466.00"},
		{6, "400004", false, "64242.00"},
		{6, "240000", false, "49300.00"},
		{3, "240000", false, "54678.00"},
	} {
		in := baseEstimate()
		in.AccountingType = SingleEntry
		for month := 1; month <= tc.secondary; month++ {
			in.Advances = append(in.Advances, Advance{Month: month, SideActivity: true})
		}
		in.Income = []decimal.Money{m(tc.profit)}
		in.VoluntarySocialInsurance = tc.voluntary
		got := rowOf(t, estimate(t, in), country.LevySocial)
		if s(got.Due) != tc.want {
			t.Errorf("%d secondary months, profit %s, voluntary %t: social %s, want %s", tc.secondary, tc.profit, tc.voluntary, s(got.Due), tc.want)
		}
	}
}

func TestEmploymentLimitsSocialInsuranceWithoutReducingHealthInsurance(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType = SingleEntry
	in.Income = []decimal.Money{m("600000")}
	for _, tc := range []struct {
		employment, want string
	}{
		{"0", "96360.00 40500.00"},
		{"2300000", "14722.00 40500.00"},
		{"2350415", "1.00 40500.00"},
		{"2350416", "0.00 40500.00"},
		{"2350417", "0.00 40500.00"},
	} {
		in.EmploymentSocialBase = m(tc.employment)
		e := estimate(t, in)
		if got := s(rowOf(t, e, country.LevySocial).Due, rowOf(t, e, country.LevyHealth).Due); got != tc.want {
			t.Errorf("employment base %s: social and health %s, want %s", tc.employment, got, tc.want)
		}
	}
}

func TestInactiveMonthReducesBothAnnualMinimums(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year          int
		full, reduced string
	}{
		{2025, "57098.00 37712.00", "52340.00 34569.00"},
		{2026, "60056.00 39664.00", "55051.00 36358.00"},
		{2027, "63363.00 41848.00", "58083.00 38360.00"},
	} {
		in := baseEstimate()
		in.Year = tc.year
		for _, period := range []struct {
			inactive bool
			want     string
		}{{false, tc.full}, {true, tc.reduced}} {
			in.Advances = []Advance{{Month: 2, Inactive: period.inactive}}
			e := estimate(t, in)
			if got := s(rowOf(t, e, country.LevySocial).Due, rowOf(t, e, country.LevyHealth).Due); got != period.want {
				t.Errorf("%d, February inactive %t: social and health %s, want %s", tc.year, period.inactive, got, period.want)
			}
		}
	}
}
