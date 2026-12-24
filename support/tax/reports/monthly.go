package reports

import (
	"fmt"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type MonthlyOptions struct {
	Ledger
	Year       int
	IncomePct  *num.Percentage
	ExpensePct *num.Percentage
}

type MonthSum struct {
	Month    int
	Income   decimal.Money
	Expenses decimal.Money
}

type MonthlySummary struct {
	Months []MonthSum
	Total  Totals
}

func adjust(m decimal.Money, p *num.Percentage) decimal.Money {
	if p == nil {
		return m
	}
	v := decimal.Add(m.Amount, decimal.Mul(m.Amount, p.Base())).Rescale(0)
	if v.IsNegative() {
		v = num.MakeAmount(0, 0)
	}
	return decimal.NewMoney(v)
}

func Monthly(opts MonthlyOptions) MonthlySummary {
	span := yearSpan(opts.Year)
	im, em := sumBy(inSpan(opts.Income, span), Months), sumBy(inSpan(opts.Costs, span), Months)
	var s MonthlySummary
	sums := Sums{decimal.ZeroMoney(), decimal.ZeroMoney()}
	for m := 1; m <= monthsInYear; m++ {
		key := fmt.Sprintf("%d-%02d", opts.Year, m)
		i, e := im[key].Round(), em[key].Round()
		sums = Sums{sums.Income.Plus(i), sums.Expenses.Plus(e)}
		s.Months = append(s.Months, MonthSum{m, adjust(i, opts.IncomePct), adjust(e, opts.ExpensePct)})
	}
	s.Total = sums.totals()
	return s
}
