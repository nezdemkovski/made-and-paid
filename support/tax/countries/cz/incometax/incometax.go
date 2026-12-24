package incometax

import (
	"app/support/tax/country"
	"app/support/tax/decimal"
)

type AccountingType string

const (
	FlatTax     AccountingType = "flat_tax"
	FlatRate    AccountingType = "flat_rate"
	SingleEntry AccountingType = "single_entry"
	DoubleEntry AccountingType = "double_entry"
)

const DefaultFlatRate = 60

const (
	monthsInYear     = 12
	monthsPerQuarter = 3
)

var hundred = decimal.Int(100)

type EstimateOptions struct {
	Person
	Months                   int
	AccountingType           AccountingType
	FlatRate                 *int
	FlatTaxBand              FlatTaxBand
	Income                   []decimal.Money
	Expenses                 []decimal.Money
	CurrentIncome            []decimal.Money
	CurrentExpenses          []decimal.Money
	ReducedSocialInsurance   bool
	VoluntarySocialInsurance bool
	EmploymentSocialBase     decimal.Money
	EETOff                   bool
	Advances                 []Advance
	Deductions               Deductions
}

type EstimateRow struct {
	Kind         country.Levy
	Due          decimal.Money
	Paid         decimal.Money
	Balance      decimal.Money
	Difference   decimal.Money
	Underpayment decimal.Money
}

type Estimate struct {
	Income          decimal.Money
	Expenses        decimal.Money
	Profit          decimal.Money
	SideActivity    bool
	Rows            []EstimateRow
	AppliedFlatRate int
}

func EstimateYear(opts EstimateOptions) (Estimate, error) {
	c, ok := constants[opts.Year]
	if !ok {
		return Estimate{}, &country.InputError{Location: "year", Value: opts.Year, Message: "no income tax schedule for this year"}
	}
	adv := advancesByMonth(opts.Advances)
	months := min(monthsInYear, max(0, opts.Months))
	annual, current := opts.earnings()
	rate := DefaultFlatRate
	if opts.FlatRate != nil {
		rate = *opts.FlatRate
	}
	if opts.AccountingType == FlatRate {
		if _, ok := c.FlatRateCaps[rate]; !ok {
			return Estimate{}, &country.InputError{Location: "flatRate", Value: rate, Message: "unsupported expense rate"}
		}
		for _, share := range opts.Deductions.RateShares {
			if _, ok := c.FlatRateCaps[share.Rate]; !ok || share.Receipts.OrZero().Amount.Compare(decimal.Zero()) < 0 {
				return Estimate{}, &country.InputError{Location: "rateShares", Value: share, Message: "expected nonnegative receipts at a supported rate"}
			}
		}
	}
	out := Estimate{
		AppliedFlatRate: rate,
		Income:          decimal.NewMoney(current.income.Rescale(decimal.MoneyScale)),
	}
	if opts.AccountingType == FlatTax {
		out.Expenses, out.Profit = decimal.ZeroMoney(), out.Income
		out.Rows = adv.flatTaxRows(c, opts.FlatTaxBand, opts.EETOff, months)
		return out, nil
	}

	mins := minimums(opts.Year)
	activity := adv.insuranceMonths()
	profit, _ := annual.profit(c, rate, opts)
	currentProfit, expenses := current.profit(c, rate, opts)
	currentActivity := adv[:months].insuranceMonths()

	minSocialBase := mins.SocialBase.Amount
	if opts.ReducedSocialInsurance && mins.ReducedSocialBase != nil {
		minSocialBase = mins.ReducedSocialBase.Amount
	}
	socialDue := socialContribution(currentProfit, minSocialBase, c, currentActivity, opts)
	socialAnnual := socialContribution(profit, minSocialBase, c, activity, opts)
	healthDue := healthContribution(currentProfit, mins.HealthBase.Amount, c, currentActivity.healthMinimum)
	healthAnnual := healthContribution(profit, mins.HealthBase.Amount, c, activity.healthMinimum)
	taxDue := opts.taxOn(currentProfit, annual.income, months)
	taxAnnual := opts.taxOn(profit, annual.income, monthsInYear)
	out.Expenses = decimal.NewMoney(expenses.Rescale(decimal.MoneyScale))
	out.Profit = decimal.NewMoney(currentProfit.Rescale(decimal.MoneyScale))
	out.SideActivity = activity.side > 0 && activity.main == 0
	out.Rows = []EstimateRow{
		adv.row(levyDue{kind: country.LevySocial, due: socialDue, annual: socialAnnual}, months),
		adv.row(levyDue{kind: country.LevyHealth, due: healthDue, annual: healthAnnual}, months),
		adv.row(levyDue{kind: country.LevyIncomeTax, due: taxDue, annual: taxAnnual}, months),
	}
	return out, nil
}
