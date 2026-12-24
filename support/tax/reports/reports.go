package reports

import "app/support/tax/decimal"

const totalKey = "total"

const untaggedKey = "none"

func Sum(amounts []decimal.Money) decimal.Money {
	s := decimal.ZeroMoney()
	for _, a := range amounts {
		s = s.Plus(a)
	}
	return s.Round()
}

type Sums struct {
	Income   decimal.Money
	Expenses decimal.Money
}

func (s Sums) orZero() Sums { return Sums{s.Income.OrZero(), s.Expenses.OrZero()} }

func (s Sums) result() decimal.Money { return s.Income.Minus(s.Expenses) }

type Totals struct {
	Income   decimal.Money
	Expenses decimal.Money
	Result   decimal.Money
}

func (s Sums) totals() Totals {
	return Totals{s.Income.Round(), s.Expenses.Round(), s.result().Round()}
}
