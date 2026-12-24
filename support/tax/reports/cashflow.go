package reports

import "app/support/tax/decimal"

type Flow struct {
	Span
	Income   decimal.Money
	Expenses decimal.Money
	Net      decimal.Money
}

type CashflowOptions struct {
	From     string
	Weeks    []Span
	Incoming []Owed
	Outgoing []Owed
}

type Cashflow struct {
	Overdue Flow
	Weeks   []Flow
	Totals  Flow
}

func flowOf(list []Owed, keep func(string) bool) decimal.Money {
	s := decimal.ZeroMoney()
	for _, o := range list {
		if keep(o.Date) {
			s = s.Plus(o.Amount)
		}
	}
	return s.Round()
}

func CashflowOf(opts CashflowOptions) Cashflow {
	var c Cashflow
	before := func(d string) bool { return d < opts.From }
	bi, be := flowOf(opts.Incoming, before), flowOf(opts.Outgoing, before)
	c.Overdue = Flow{Income: bi, Expenses: be, Net: bi.Minus(be).Round()}
	ti, te := decimal.ZeroMoney(), decimal.ZeroMoney()
	for _, w := range opts.Weeks {
		within := func(d string) bool { return d >= w.From && d <= w.To }
		i, e := flowOf(opts.Incoming, within), flowOf(opts.Outgoing, within)
		c.Weeks = append(c.Weeks, Flow{w, i, e, i.Minus(e).Round()})
		ti, te = ti.Plus(i), te.Plus(e)
	}
	c.Totals = Flow{Income: ti.Round(), Expenses: te.Round(), Net: ti.Minus(te).Round()}
	return c
}
