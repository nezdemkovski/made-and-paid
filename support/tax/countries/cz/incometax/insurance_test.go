package incometax

import (
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestSideActivityBelowTheThreshold(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Income = []decimal.Money{m("200000")}
	for i := 1; i <= 12; i++ {
		in.Advances = append(in.Advances, Advance{Month: i, SideActivity: true, HealthMinimum: ptr(false)})
	}
	e := estimate(t, in)
	r := rowOf(t, e, country.LevySocial)
	if got := s(rowOf(t, e, country.LevyHealth).Due); got != "5400.00" {
		t.Fatal(got)
	}
	if !e.SideActivity || s(r.Due, r.Underpayment) != "0.00 0.00" {
		t.Fatal(r)
	}
}

func TestInsuranceUsesActivityPerMonth(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType = SingleEntry
	in.Income = []decimal.Money{m("12000")}
	in.Advances = []Advance{
		{Month: 1},
		{Month: 2, SideActivity: true, HealthMinimum: ptr(false)},
	}
	for month := 3; month <= 12; month++ {
		in.Advances = append(in.Advances, Advance{Month: month, Inactive: true})
	}
	e := estimate(t, in)
	if got := s(rowOf(t, e, country.LevySocial).Underpayment, rowOf(t, e, country.LevyHealth).Underpayment); got != "5005.00 3306.00" {
		t.Fatal(got)
	}
}

func TestSideActivityIsInsuredAtTheAdjustedThreshold(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year         int
		income, want string
	}{
		{2025, "9303.99", "0.00"},
		{2025, "9304", "1496.00"},
		{2026, "9786.99", "0.00"},
		{2026, "9787", "1574.00"},
	} {
		in := baseEstimate()
		in.Year, in.AccountingType, in.Income = tc.year, SingleEntry, []decimal.Money{m(tc.income)}
		in.Advances = []Advance{{Month: 1, SideActivity: true}}
		for month := 2; month <= 12; month++ {
			in.Advances = append(in.Advances, Advance{Month: month, Inactive: true})
		}
		if got := s(rowOf(t, estimate(t, in), country.LevySocial).Underpayment); got != tc.want {
			t.Errorf("%d at %s: got %s, want %s", tc.year, tc.income, got, tc.want)
		}
	}
}

func TestVoluntarySocialInsuranceRespectsInsuredLeaveAndTheEmploymentCap(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.VoluntarySocialInsurance = true
	for month := 1; month <= 12; month++ {
		in.Advances = append(in.Advances, Advance{Month: month, SideActivity: true, InsuredLeave: month == 1})
	}
	if got := s(rowOf(t, estimate(t, in), country.LevySocial).Underpayment); got != "17304.00" {
		t.Fatal(got)
	}
	in.EmploymentSocialBase = m("2350416")
	if got := s(rowOf(t, estimate(t, in), country.LevySocial).Underpayment); got != "0.00" {
		t.Fatal(got)
	}
}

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

func TestChosenBaseRespectsParticipationMinimumAndEmploymentCeiling(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Deductions.ChosenSocialBase = m("500000")
	in.EmploymentSocialBase = m("2050416")
	if got := s(rowOf(t, estimate(t, in), country.LevySocial).Due); got != "87600.00" {
		t.Fatal(got)
	}
	in.EmploymentSocialBase = m("0")
	for i := 1; i <= 12; i++ {
		in.Advances = append(in.Advances, Advance{Month: i, SideActivity: true})
	}
	if got := s(rowOf(t, estimate(t, in), country.LevySocial).Due); got != "0.00" {
		t.Fatal(got)
	}
	in.VoluntarySocialInsurance = true
	if got := s(rowOf(t, estimate(t, in), country.LevySocial).Due); got != "146000.00" {
		t.Fatal(got)
	}
	in.Deductions.ChosenSocialBase = m("1")
	if got := s(rowOf(t, estimate(t, in), country.LevySocial).Due); got != "18877.00" {
		t.Fatal(got)
	}
}
