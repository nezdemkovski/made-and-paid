package reports

import "app/support/tax/decimal"

type Row struct {
	Key          string
	Income       decimal.Money
	Expenses     decimal.Money
	Result       decimal.Money
	PrevIncome   decimal.Money
	PrevExpenses decimal.Money
	PrevResult   decimal.Money
	IncomeYoy    *decimal.Money
	ExpensesYoy  *decimal.Money
	ResultYoy    *decimal.Money
}

type yearOnYear struct {
	key      string
	current  Sums
	previous Sums
}

func (y yearOnYear) row() Row {
	c, p := y.current.orZero(), y.previous.orZero()
	return Row{
		Key: y.key, Income: c.Income.Round(), Expenses: c.Expenses.Round(), Result: c.result().Round(),
		PrevIncome: p.Income.Round(), PrevExpenses: p.Expenses.Round(), PrevResult: p.result().Round(),
		IncomeYoy:   change{c.Income, p.Income}.percent(),
		ExpensesYoy: change{c.Expenses, p.Expenses}.percent(),
		ResultYoy:   change{c.result(), p.result()}.percent(),
	}
}

type YearOptions struct {
	Ledger
	Year   int
	Period Period
}

type YearTable struct {
	Rows     []Row
	Totals   Row
	Headline Totals
}

func Year(opts YearOptions) YearTable {
	inc, exp := sumBy(opts.Income, opts.Period), sumBy(opts.Costs, opts.Period)
	var t YearTable
	cur, prev := Sums{decimal.ZeroMoney(), decimal.ZeroMoney()}, Sums{decimal.ZeroMoney(), decimal.ZeroMoney()}
	selected := cur
	for _, key := range reportKeys(opts.Year, opts.Period) {
		pk := prevKeyOf(key, opts.Period)
		r := yearOnYear{key: key, current: Sums{inc[key], exp[key]}, previous: Sums{inc[pk], exp[pk]}}.row()
		t.Rows = append(t.Rows, r)
		if yearOf(key) == opts.Year {
			selected = Sums{selected.Income.Plus(r.Income), selected.Expenses.Plus(r.Expenses)}
		}
		cur = Sums{cur.Income.Plus(r.Income), cur.Expenses.Plus(r.Expenses)}
		prev = Sums{prev.Income.Plus(r.PrevIncome), prev.Expenses.Plus(r.PrevExpenses)}
	}
	if opts.Period == Years {
		prev = Sums{decimal.ZeroMoney(), decimal.ZeroMoney()}
	}
	t.Headline = selected.totals()
	t.Totals = yearOnYear{key: totalKey, current: cur, previous: prev}.row()
	return t
}
