package incometax

import (
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestCraftAndOtherTradeRequireSeparateRates(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Income = []decimal.Money{m("100000"), m("100000")}
	in.Deductions.RateShares = []RateShare{{Rate: 80, Receipts: m("100000")}}
	if got := s(estimate(t, in).Expenses); got != "140000.00" {
		t.Errorf("TAX-03 craft receipts at 80%% and other trade at 60%% require separate allowances: expenses %s, want 140000.00", got)
	}
}

func TestConsecutiveHousingLoansCoverTwelveDistinctMonths(t *testing.T) {
	t.Parallel()
	loans := []Mortgage{{Amount: m("60000"), Months: 6, AcquiredAfter2021: true}, {Amount: m("60000"), Months: 6, AcquiredAfter2021: true}}
	loans[0].PaidMonths = []int{1, 2, 3, 4, 5, 6}
	loans[1].PaidMonths = []int{7, 8, 9, 10, 11, 12}
	if got := mortgageInterest(loans, constants[2026]); got.Compare(d("120000")) != 0 {
		t.Errorf("TAX-06 payments in January–June and July–December: deductible interest %s, want 120000", got)
	}
}

func TestFirstMandatoryRecordedSaleCreditIn2027(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Year, in.AccountingType = 2027, SingleEntry
	in.Deductions.RegistrationCredit = true
	in.Income = []decimal.Money{m("240000")}
	if got := s(rowOf(t, estimate(t, in), country.LevyIncomeTax).Due); got != "160.00" {
		t.Errorf("TAX-10 eligible first mandatory sale with 5000 credit claimed: tax %s, want 160.00", got)
	}
	in.Income = []decimal.Money{m("210000")}
	in.Deductions.EmploymentIncome = m("100000")
	if got := s(rowOf(t, estimate(t, in), country.LevyIncomeTax).Due); got != "15000.00" {
		t.Errorf("TAX-10 credit limited to 660 by business profit despite wages: tax %s, want 15000.00", got)
	}
}

func TestChildBonusIncludesQualifyingEmploymentIncome(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType = SingleEntry
	in.Income = []decimal.Money{m("100000")}
	in.Deductions.EmploymentIncome = m("40000")
	in.Children = []Child{{Months: 12}}
	if got := s(rowOf(t, estimate(t, in), country.LevyIncomeTax).Due); got != "-15204.00" {
		t.Errorf("TAX-11 100000 business receipts plus 40000 qualifying wages: tax %s, want -15204.00", got)
	}
}

func TestInsuredLeaveReducesAnnualHealthMinimum(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Advances = []Advance{{Month: 2, InsuredLeave: true, HealthMinimum: ptr(false)}}
	if got := s(rowOf(t, estimate(t, in), country.LevyHealth).Due); got != "36358.00" {
		t.Errorf("TAX-14 certified incapacity with sickness benefit throughout February 2026: health %s, want 36358.00", got)
	}
}

func TestWorkingPensionerClaimingFullYearSocialDiscount(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType = SingleEntry
	in.Income = []decimal.Money{m("600000")}
	for month := 1; month <= 12; month++ {
		in.Advances = append(in.Advances, Advance{Month: month, SideActivity: true, PensionDiscount: true})
	}
	if got := s(rowOf(t, estimate(t, in), country.LevySocial).Due); got != "74910.00" {
		t.Errorf("TAX-16 claimed pensioner discount of 21450: social %s, want 74910.00", got)
	}
}

func TestFlatTaxEntryInAprilCountsNinePayments(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Year, in.AccountingType, in.FlatTaxBand = 2025, FlatTax, FirstBand
	in.Advances = []Advance{{Month: 1, Inactive: true, OutsideFlatTax: true}, {Month: 2, Inactive: true, OutsideFlatTax: true}, {Month: 3, Inactive: true, OutsideFlatTax: true}}
	e := estimate(t, in)
	if got := s(rowOf(t, e, country.LevySocial).Due, rowOf(t, e, country.LevyHealth).Due, rowOf(t, e, country.LevyIncomeTax).Due); got != "49257.00 28287.00 900.00" {
		t.Errorf("TAX-18 started business and entered first band in April 2025: social, health and tax %s, want 49257.00 28287.00 900.00", got)
	}
}

func TestGiftEligibilityUsesCombinedBase(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType = SingleEntry
	in.ApplyBasicDiscount = false
	in.Deductions.OtherBase = m("60000")
	in.Income = []decimal.Money{m("40000")}
	before := rowOf(t, estimate(t, in), country.LevyIncomeTax).Due
	in.Deductions.Gifts = []decimal.Money{m("801")}
	after := rowOf(t, estimate(t, in), country.LevyIncomeTax).Due
	if s(before, after) != "15000.00 15000.00" {
		t.Errorf("TAX-05 40000 profit plus 60000 other taxable income: gift of 801 changed tax from %s to %s, want no change", s(before), s(after))
	}
}

func TestStudentAndPreschoolCreditsUseEligibleMonthsAndSeparateChildCaps(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType = SingleEntry
	in.Income = []decimal.Money{m("500000")}
	in.Deductions.StudentMonths = 6
	in.Deductions.Preschool = []decimal.Money{m("30000"), m("1000")}
	for _, tc := range []struct {
		year int
		want string
	}{{2026, "44160.00"}, {2027, "16250.00"}} {
		in.Year = tc.year
		if got := s(rowOf(t, estimate(t, in), country.LevyIncomeTax).Due); got != tc.want {
			t.Errorf("%d: income tax %s, want %s", tc.year, got, tc.want)
		}
	}
}

func TestAccrualAdjustmentKeepsLossSeparateFromTaxableWages(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType = DoubleEntry
	in.ApplyBasicDiscount = false
	in.Income = []decimal.Money{m("100000")}
	in.Expenses = []decimal.Money{m("110000")}
	in.Deductions.AccrualAdjustment = m("-500")
	in.Deductions.ExpenseAdjustment = m("500")
	in.Deductions.EmploymentIncome = m("50000")
	in.Deductions.OtherBase = m("5000")
	e := estimate(t, in)
	if got := s(e.Profit, rowOf(t, e, country.LevyIncomeTax).Due); got != "-11000.00 7500.00" {
		t.Errorf("loss and income tax %s", got)
	}
}

func TestClaimedPensionDiscountUsesWorkedMonthsIncludingInsuredLeave(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Advances = []Advance{{Month: 2, InsuredLeave: true}, {Month: 3, PensionDiscount: true}}
	if got := s(rowOf(t, estimate(t, in), country.LevySocial).Due); got != "54029.00" {
		t.Errorf("gross 55051 less 1022, got %s", got)
	}
}

func TestActivityAllowancesApplySeparateCapsAndScaleTheCurrentReceiptsOnly(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.Income = []decimal.Money{m("3000000")}
	in.CurrentIncome = []decimal.Money{m("120000")}
	in.Deductions.RateShares = []RateShare{{Rate: 80, Receipts: m("2100000")}, {Rate: 40, Receipts: m("300000")}}
	e := estimate(t, in)
	if got := s(e.Expenses, e.Profit, rowOf(t, e, country.LevyIncomeTax).Underpayment); got != "90000.00 30000.00 107160.00" {
		t.Errorf("current expenses, profit and full-year tax %s", got)
	}
}

func TestInvalidAllocationDoesNotSilentlyRemoveTheExpenseDeduction(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		rate   int
		shares []RateShare
		want   string
	}{
		{50, nil, "country: flatRate: unsupported expense rate"},
		{60, []RateShare{{Rate: 50, Receipts: m("100")}}, "country: rateShares: expected nonnegative receipts at a supported rate"},
		{60, []RateShare{{Rate: 80, Receipts: m("-1")}}, "country: rateShares: expected nonnegative receipts at a supported rate"},
	} {
		in := baseEstimate()
		in.Income = []decimal.Money{m("100")}
		in.FlatRate = &tc.rate
		in.Deductions.RateShares = tc.shares
		if _, err := EstimateYear(in); err == nil || err.Error() != tc.want {
			t.Errorf("rate %d, shares %v: got %v, want %s", tc.rate, tc.shares, err, tc.want)
		}
	}
}

func TestDatedCorrectionsStayInAnnualProjectionBeforeRecognition(t *testing.T) {
	t.Parallel()
	for _, method := range []AccountingType{DoubleEntry, SingleEntry} {
		in := baseEstimate()
		in.AccountingType = method
		in.Months = 3
		in.Deductions = Deductions{AdjustmentMonth: 4, AccrualAdjustment: m("1000"), ExpenseAdjustment: m("200"), FXIncomeAdjustment: m("120"), FXExpenseAdjustment: m("-80")}
		expected := "1000.00 200.00"
		if method == SingleEntry {
			expected = "120.00 -80.00"
		}
		annual, current := in.earnings()
		if s(decimal.NewMoney(annual.income), decimal.NewMoney(annual.expenses)) != expected || !current.income.IsZero() || !current.expenses.IsZero() {
			t.Fatal(method, annual, current)
		}
		in.Months = 4
		_, current = in.earnings()
		if s(decimal.NewMoney(current.income), decimal.NewMoney(current.expenses)) != expected {
			t.Fatal(method, current)
		}
	}
}
