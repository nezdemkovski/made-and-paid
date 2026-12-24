package incometax

import (
	"math/bits"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

var minGiftShare = d("0.02")

func floorHundreds(a num.Amount) num.Amount {
	q := decimal.Div(a, hundred).Rescale(0)
	if decimal.Mul(q, hundred).Compare(a) > 0 {
		q = q.Subtract(num.MakeAmount(1, 0))
	}
	return decimal.Mul(q, hundred).Rescale(0)
}

type Mortgage struct {
	Amount            decimal.Money
	Months            int
	AcquiredAfter2021 bool
	PaidMonths        []int
}

type RateShare struct {
	Rate     int
	Receipts decimal.Money
}

type Deductions struct {
	AdjustmentMonth     int
	ChosenSocialBase    decimal.Money
	EmploymentIncome    decimal.Money
	OtherBase           decimal.Money
	FXIncomeAdjustment  decimal.Money
	FXExpenseAdjustment decimal.Money
	ExpenseAdjustment   decimal.Money
	AccrualAdjustment   decimal.Money
	RateShares          []RateShare
	StudentMonths       int
	Preschool           []decimal.Money
	RegistrationCredit  bool
	Gifts               []decimal.Money
	Mortgages           []Mortgage
	Pension             []decimal.Money
	LifeInsurance       []decimal.Money
	LongTermCare        []decimal.Money
	Investment          []decimal.Money
}

type loanInterest struct {
	amount   num.Amount
	months   int
	calendar uint16
}

func (l loanInterest) add(m Mortgage) loanInterest {
	l.amount = decimal.Add(l.amount, m.Amount.OrZero().Amount)
	if len(m.PaidMonths) == 0 {
		l.months = max(l.months, min(monthsInYear, max(0, m.Months)))
	}
	for _, month := range m.PaidMonths {
		l.calendar |= 1 << uint(month-1)
	}
	l.months = max(l.months, bits.OnesCount16(l.calendar))
	return l
}

func prorated(limit num.Amount, months int) num.Amount {
	return decimal.Div(decimal.Mul(limit, decimal.Int(months)), decimal.Int(monthsInYear))
}

func mortgageInterest(list []Mortgage, c Constants) num.Amount {
	recent, older, all := loanInterest{amount: decimal.Zero()}, loanInterest{amount: decimal.Zero()}, loanInterest{amount: decimal.Zero()}
	for _, m := range list {
		if m.AcquiredAfter2021 {
			recent = recent.add(m)
		} else {
			older = older.add(m)
		}
		all = all.add(m)
	}
	allowed := decimal.Min(recent.amount, prorated(c.MortgageCapAfter2021, recent.months))
	left := decimal.Max(decimal.Zero(), decimal.Sub(prorated(c.MortgageCap, all.months), allowed))
	return decimal.Add(allowed, decimal.Min(decimal.Min(older.amount, prorated(c.MortgageCap, older.months)), left))
}

func taxBase(profit num.Amount, dd Deductions, year int) num.Amount {
	c := constants[year]
	gifts := sumMoney(dd.Gifts)
	allowed := decimal.Zero()
	if gifts.Compare(c.GiftMin) >= 0 || gifts.Compare(decimal.Mul(profit, minGiftShare)) > 0 {
		allowed = decimal.Min(gifts, decimal.Mul(profit, c.GiftMaxShare))
	}
	mortgage := mortgageInterest(dd.Mortgages, c)
	savings := decimal.Min(sumMoney(dd.Pension, dd.LifeInsurance, dd.LongTermCare, dd.Investment), c.SavingsCap)
	base := decimal.Max(decimal.Zero(), decimal.Sub(decimal.Sub(decimal.Sub(profit, allowed), mortgage), savings))
	return floorHundreds(base)
}
