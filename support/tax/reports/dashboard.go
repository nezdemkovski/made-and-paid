package reports

import (
	"app/support/tax/decimal"
)

type TurnoverRow struct {
	Amount        decimal.Money
	ReverseCharge bool
	Abroad        bool
}

type TurnoverOptions struct {
	Rows  []TurnoverRow
	Limit decimal.Money
}

type TurnoverSummary struct {
	Amount        decimal.Money
	Exceeded      bool
	Share         decimal.Money
	Total         decimal.Money
	ReverseCharge decimal.Money
	Abroad        decimal.Money
}

func Turnover(opts TurnoverOptions) TurnoverSummary {
	all, rc, abroad := decimal.ZeroMoney(), decimal.ZeroMoney(), decimal.ZeroMoney()
	for _, r := range opts.Rows {
		all = all.Plus(r.Amount)
		if r.ReverseCharge {
			rc = rc.Plus(r.Amount)
		} else if r.Abroad {
			abroad = abroad.Plus(r.Amount)
		}
	}
	s := TurnoverSummary{Total: all.Round(), ReverseCharge: rc.Round(), Abroad: abroad.Round(), Amount: all.Minus(rc).Round()}
	limit := opts.Limit.OrZero()
	s.Exceeded = s.Amount.Compare(limit.Amount) > 0
	s.Share = decimal.ZeroMoney()
	if !limit.IsZero() {
		share := decimal.Proportion(decimal.Share{Amount: hundred, Part: s.Amount.Amount, Total: limit.Amount})
		s.Share = decimal.NewMoney(decimal.Min(share, hundred)).Round()
	}
	return s
}

type BucketsOptions struct {
	Ledger
	Unpaid []Entry
	Keys   []string
	Period Period
}

type Bucket struct {
	Key      string
	Income   decimal.Money
	Expenses decimal.Money
	Profit   decimal.Money
	Unpaid   decimal.Money
}

func Buckets(opts BucketsOptions) []Bucket {
	inc, exp, unpaid := sumBy(opts.Income, opts.Period), sumBy(opts.Costs, opts.Period), sumBy(opts.Unpaid, opts.Period)
	out := make([]Bucket, 0, len(opts.Keys))
	for _, k := range opts.Keys {
		i, e := inc[k].Round(), exp[k].Round()
		out = append(out, Bucket{k, i, e, i.Minus(e).Round(), unpaid[k].Round()})
	}
	return out
}

type Owed struct {
	Amount  decimal.Money
	Overdue bool
	Date    string
}

type OwedSums struct {
	Unpaid       decimal.Money
	UnpaidCount  int
	Overdue      decimal.Money
	OverdueCount int
}

type Receivables struct {
	Invoices []Owed
	Expenses []Owed
}

type UnpaidSummary struct {
	Invoices OwedSums
	Expenses OwedSums
}

func owedSums(list []Owed) OwedSums {
	s := OwedSums{Unpaid: decimal.ZeroMoney(), Overdue: decimal.ZeroMoney(), UnpaidCount: len(list)}
	for _, o := range list {
		s.Unpaid = s.Unpaid.Plus(o.Amount)
		if o.Overdue {
			s.Overdue = s.Overdue.Plus(o.Amount)
			s.OverdueCount++
		}
	}
	s.Unpaid, s.Overdue = s.Unpaid.Round(), s.Overdue.Round()
	return s
}

func Unpaid(r Receivables) UnpaidSummary {
	return UnpaidSummary{Invoices: owedSums(r.Invoices), Expenses: owedSums(r.Expenses)}
}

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
