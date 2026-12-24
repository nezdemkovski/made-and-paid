package incometax

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

const (
	childBenefitBands    = 3
	disabilityMultiplier = 2
)

var (
	bonusIncomeMultiple = decimal.Int(6)
	minimumBonus        = d("100")
)

type Child struct {
	Months      int
	Handicapped bool
}

type Person struct {
	Year                    int
	ApplyBasicDiscount      bool
	SpouseMonths            int
	SpouseHandicappedMonths int
	Children                []Child
}

func monthsOf(yearly num.Amount, months int) num.Amount {
	return prorated(yearly, min(monthsInYear, months))
}

func (opts EstimateOptions) taxOn(profit, receipts num.Amount, months int) num.Amount {
	dd := opts.Deductions
	wages := dd.EmploymentIncome.OrZero().Amount
	combined := decimal.Add(wages, decimal.Max(decimal.Zero(), decimal.Add(profit, dd.OtherBase.OrZero().Amount)))
	c := constants[opts.Year]
	credits := decimal.Zero()
	if c.StudentCredit.IsPositive() {
		credits = monthsOf(c.StudentCredit, dd.StudentMonths)
		for _, paid := range dd.Preschool {
			credits = decimal.Add(credits, decimal.Min(c.MinimumWage, paid.Amount))
		}
	}
	if dd.RegistrationCredit && c.RegistrationCredit.IsPositive() {
		available := decimal.Max(decimal.Zero(), decimal.Sub(decimal.Mul(profit, c.IncomeTaxRate), c.BasicDiscount))
		credits = decimal.Add(credits, decimal.Min(c.RegistrationCredit, available))
	}
	return incomeTax(taxBase(combined, dd, opts.Year), decimal.Add(receipts, wages), opts.Person, months, credits)
}

func incomeTax(base, receipts num.Amount, p Person, months int, discounts num.Amount) num.Amount {
	if months == 0 {
		return decimal.Zero()
	}
	c := constants[p.Year]
	low := decimal.Min(base, c.HighRateThreshold)
	high := decimal.Max(decimal.Zero(), decimal.Sub(base, c.HighRateThreshold))
	tax := decimal.Ceil(decimal.Add(decimal.Mul(low, c.IncomeTaxRate), decimal.Mul(high, c.IncomeTaxHighRate)))

	if p.ApplyBasicDiscount {
		discounts = decimal.Add(discounts, monthsOf(c.BasicDiscount, months))
	}
	discounts = decimal.Add(discounts, monthsOf(c.SpouseDiscount, p.SpouseMonths))
	discounts = decimal.Add(discounts, monthsOf(decimal.Mul(c.SpouseDiscount, decimal.Int(disabilityMultiplier)), p.SpouseHandicappedMonths))
	after := decimal.Max(decimal.Zero(), decimal.Sub(tax, discounts))
	child := decimal.Zero()
	for i, ch := range p.Children {
		amount := c.ChildBenefits[min(i, childBenefitBands-1)]
		if ch.Handicapped {
			amount = decimal.Mul(amount, decimal.Int(disabilityMultiplier))
		}
		child = decimal.Add(child, monthsOf(amount, ch.Months))
	}
	bonus := decimal.Sub(child, after)
	if bonus.IsPositive() && (receipts.Compare(decimal.Mul(c.MinimumWage, bonusIncomeMultiple)) < 0 || bonus.Compare(minimumBonus) < 0) {
		return decimal.Zero()
	}
	return decimal.Sub(after, child).Rescale(decimal.MoneyScale)
}
