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
		{Month: 6, SideActivity: true, HealthMinimum: ptr(false), Health: m("250")},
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
