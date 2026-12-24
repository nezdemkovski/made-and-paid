package reports

import "app/support/tax/decimal"

type GoalMonth struct {
	Incomes        decimal.Money
	Expenses       decimal.Money
	ActualIncome   decimal.Money
	ActualExpenses decimal.Money
}

type GoalRow struct {
	Plan       decimal.Money
	Actual     decimal.Money
	Difference decimal.Money
	Fulfilment *decimal.Money
	Behind     bool
}

type GoalSeries struct {
	Months []GoalRow
	Total  GoalRow
}

type Goals struct {
	Invoices GoalSeries
	Expenses GoalSeries
	Profits  GoalSeries
}

type goal struct {
	plan   decimal.Money
	actual decimal.Money
}

type goalTab struct {
	pick         func(GoalMonth) goal
	lessIsBetter bool
}

func (t goalTab) row(g goal) GoalRow {
	plan, actual := g.plan.OrZero(), g.actual.OrZero()
	r := GoalRow{Plan: plan.Round(), Actual: actual.Round(), Difference: actual.Minus(plan).Round()}
	if !plan.IsZero() {
		f := decimal.NewMoney(decimal.Proportion(decimal.Share{Amount: hundred, Part: actual.Amount, Total: plan.Amount}))
		r.Fulfilment = &f
	}
	if t.lessIsBetter {
		r.Behind = actual.Compare(plan.Amount) > 0
	} else {
		r.Behind = actual.Compare(plan.Amount) < 0
	}
	return r
}

func (t goalTab) series(months []GoalMonth) GoalSeries {
	s := GoalSeries{}
	sum := goal{decimal.ZeroMoney(), decimal.ZeroMoney()}
	for _, m := range months {
		r := t.row(t.pick(m))
		s.Months = append(s.Months, r)
		sum = goal{sum.plan.Plus(r.Plan), sum.actual.Plus(r.Actual)}
	}
	s.Total = t.row(sum)
	return s
}

func GoalsOf(months []GoalMonth) Goals {
	return Goals{
		Invoices: goalTab{pick: func(m GoalMonth) goal { return goal{m.Incomes, m.ActualIncome} }}.series(months),
		Expenses: goalTab{
			pick:         func(m GoalMonth) goal { return goal{m.Expenses, m.ActualExpenses} },
			lessIsBetter: true,
		}.series(months),
		Profits: goalTab{pick: func(m GoalMonth) goal {
			return goal{
				m.Incomes.OrZero().Minus(m.Expenses.OrZero()),
				m.ActualIncome.OrZero().Minus(m.ActualExpenses.OrZero()),
			}
		}}.series(months),
	}
}
