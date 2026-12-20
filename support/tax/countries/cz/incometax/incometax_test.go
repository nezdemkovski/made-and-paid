package incometax

import (
	"strings"
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func m(s string) decimal.Money { return decimal.NewMoney(d(s)) }

func s(ms ...decimal.Money) string {
	out := make([]string, len(ms))
	for i, x := range ms {
		out[i] = x.Rescale(2).String()
	}
	return strings.Join(out, " ")
}

func estimate(t *testing.T, in EstimateOptions) Estimate {
	t.Helper()
	e, err := EstimateYear(in)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func baseEstimate() EstimateOptions {
	return EstimateOptions{Person: Person{Year: 2026, ApplyBasicDiscount: true}, Months: 12, AccountingType: FlatRate, FlatRate: ptr(60)}
}

func rowOf(t *testing.T, e Estimate, kind country.Levy) EstimateRow {
	t.Helper()
	for _, r := range e.Rows {
		if r.Kind == kind {
			return r
		}
	}
	t.Fatalf("no %s row", kind)
	return EstimateRow{}
}

func TestNoIncomeStillUsesTheInsuranceMinimum(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Advances = []Advance{{Month: 12, Social: m("5005"), Health: m("3306"), IncomeTax: m("0")}}
	e := estimate(t, in)
	if got := s(rowOf(t, e, country.LevySocial).Balance, rowOf(t, e, country.LevyHealth).Balance, rowOf(t, e, country.LevyIncomeTax).Balance); got != "55051.00 36358.00 0.00" {
		t.Fatal(got)
	}
	if got := s(rowOf(t, e, country.LevySocial).Difference, rowOf(t, e, country.LevyHealth).Difference, rowOf(t, e, country.LevyIncomeTax).Difference); got != "-55051.00 -36358.00 0.00" {
		t.Fatal(got)
	}
	if got := s(rowOf(t, e, country.LevySocial).Underpayment); got != "55051.00" {
		t.Fatal(got)
	}
}

func TestAnnualInsuranceRoundsContributionsUp(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Income = []decimal.Money{m("1000374.01")}
	e := estimate(t, in)
	if got := s(rowOf(t, e, country.LevySocial).Underpayment, rowOf(t, e, country.LevyHealth).Underpayment, rowOf(t, e, country.LevyIncomeTax).Underpayment); got != "64265.00 39664.00 29175.00" {
		t.Fatal(got)
	}
}

func TestCurrentBalanceUsesOnlyThePeriodToDate(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Months, in.AccountingType = 6, SingleEntry
	in.Income, in.CurrentIncome = []decimal.Money{m("400000")}, []decimal.Money{}
	in.Advances = []Advance{
		{Month: 6, SideActivity: true, Health: m("250")},
		{Month: 12, Health: m("3306")},
	}
	health := rowOf(t, estimate(t, in), country.LevyHealth)
	if got := s(health.Due, health.Paid, health.Underpayment); got != "16527.00 250.00 32802.00" {
		t.Fatal(got)
	}
	in.CurrentIncome = []decimal.Money{m("200000")}
	estimate := estimate(t, in)
	if got := s(estimate.Income, estimate.Profit); got != "200000.00 200000.00" {
		t.Fatal(got)
	}
	tax := rowOf(t, estimate, country.LevyIncomeTax)
	if got := s(tax.Due, tax.Underpayment); got != "14580.00 29160.00" {
		t.Fatal(got)
	}
}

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

func TestSideActivityBelowTheThreshold(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Income = []decimal.Money{m("200000")}
	for i := 1; i <= 12; i++ {
		in.Advances = append(in.Advances, Advance{Month: i, SideActivity: true})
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
		{Month: 2, SideActivity: true},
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

func TestSocialAdvancePeriods2026(t *testing.T) {
	t.Parallel()
	info, _ := Year(2026)
	periods := info.SocialAdvancePeriods
	if len(periods) != 2 || periods[0].FromMonth != 1 || periods[1].FromMonth != 7 ||
		s(periods[0].Normal, periods[1].Normal, periods[0].Reduced, periods[1].Reduced) != "5720.00 5005.00 3575.00 3575.00" {
		t.Fatal(periods)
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

func TestEETOffOnlyChangesFirstBandIncomeTaxIn2027(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year int
		band FlatTaxBand
		off  bool
		want string
	}{
		{2026, FirstBand, true, "100.00"},
		{2027, FirstBand, false, "100.00"},
		{2027, FirstBand, true, "1500.00"},
		{2027, SecondBand, true, "4963.00"},
		{2027, ThirdBand, true, "9320.00"},
	} {
		in := baseEstimate()
		in.Year, in.AccountingType, in.Months, in.FlatTaxBand, in.EETOff = tc.year, FlatTax, 1, tc.band, tc.off
		if got := s(rowOf(t, estimate(t, in), country.LevyIncomeTax).Due); got != tc.want {
			t.Errorf("%+v got %s", tc, got)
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

func TestFlatTaxBand(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		band FlatTaxBand
		dues string
	}{
		{name: "first band", band: FirstBand, dues: "17268.00 9918.00 300.00"},
		{name: "the first band when none is named", dues: "17268.00 9918.00 300.00"},
		{name: "second band", band: SecondBand, dues: "24573.00 10773.00 14889.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			in := baseEstimate()
			in.AccountingType, in.FlatTaxBand, in.Months = FlatTax, tc.band, 3
			e := estimate(t, in)
			if got := s(rowOf(t, e, country.LevySocial).Due, rowOf(t, e, country.LevyHealth).Due, rowOf(t, e, country.LevyIncomeTax).Due); got != tc.dues {
				t.Fatal(got)
			}
		})
	}
}

func newLoan(amount string, months int) Mortgage {
	return Mortgage{Amount: m(amount), Months: months, AcquiredAfter2021: true}
}

func oldLoan(amount string, months int) Mortgage {
	return Mortgage{Amount: m(amount), Months: months}
}

func TestTaxBase(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		profit string
		dd     Deductions
		want   string
	}{
		{name: "gifts and capped savings deducted", profit: "500000",
			dd:   Deductions{Gifts: []decimal.Money{m("5000")}, Pension: []decimal.Money{m("30000")}, LifeInsurance: []decimal.Money{m("30000")}},
			want: "447000"},
		{name: "rounded down to hundreds", profit: "100050", want: "100000"},
		{name: "gifts below the minimum are not deductible", profit: "100000", dd: Deductions{Gifts: []decimal.Money{m("500")}}, want: "100000"},
		{name: "mortgage interest for part of the year", profit: "500000",
			dd: Deductions{Mortgages: []Mortgage{{Amount: m("100000"), Months: 6, AcquiredAfter2021: true}}}, want: "425000"},
		{name: "new loans share one household limit", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{newLoan("150000", 12), newLoan("150000", 12)}}, want: "850000"},
		{name: "new loans paid in the same months share the prorated limit", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{newLoan("60000", 6), newLoan("60000", 6)}}, want: "925000"},
		{name: "old loans fill the overall limit left by new loans", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{oldLoan("300000", 12), newLoan("150000", 12)}}, want: "700000"},
		{name: "small old loan adds to a full new limit", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{oldLoan("50000", 12), newLoan("150000", 12)}}, want: "800000"},
		{name: "old loans above the overall limit", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{oldLoan("450000", 12), newLoan("50000", 12)}}, want: "700000"},
		{name: "both kinds above their limits", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{oldLoan("450000", 12), newLoan("200000", 12)}}, want: "700000"},
		{name: "old loan for part of the year", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{oldLoan("200000", 6)}}, want: "850000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := taxBase(d(tc.profit), tc.dd, 2026); got.String() != tc.want {
				t.Fatal(got)
			}
		})
	}
}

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
		if got := incomeTax(d(tc.base), d("1000000"), p, 12); got.String() != tc.want {
			t.Errorf("base %s: %s, want %s", tc.base, got, tc.want)
		}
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
	if Supported(2024) || Supported(2028) || !Supported(2025) || !Supported(2026) || !Supported(2027) {
		t.Fatalf("unexpected schedules: %v", Years())
	}
}

func TestDonationThresholds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ profit, gift, base string }{
		{"100000", "999.99", "100000"},
		{"100000", "1000", "99000"},
		{"40000", "799.99", "40000"},
		{"40000", "800", "40000"},
		{"40000", "801", "39100"},
		{"40000", "800.01", "39100"},
	} {
		got := taxBase(d(tc.profit), Deductions{Gifts: []decimal.Money{m(tc.gift)}}, 2026)
		if got.String() != tc.base {
			t.Errorf("profit %s, gift %s: base %s, want %s", tc.profit, tc.gift, got, tc.base)
		}
	}
}
