package incometax

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

func sumMoney(lists ...[]decimal.Money) num.Amount {
	s := decimal.Zero()
	for _, l := range lists {
		for _, m := range l {
			s = decimal.Add(s, m.OrZero().Amount)
		}
	}
	return s
}

type earnings struct {
	income   num.Amount
	expenses num.Amount
}

func (opts EstimateOptions) earnings() (annual, current earnings) {
	annual = earnings{income: sumMoney(opts.Income), expenses: sumMoney(opts.Expenses)}
	current = annual
	if opts.CurrentIncome != nil {
		current.income = sumMoney(opts.CurrentIncome)
	}
	if opts.CurrentExpenses != nil {
		current.expenses = sumMoney(opts.CurrentExpenses)
	}
	dd := opts.Deductions
	var income, expenses decimal.Money
	switch opts.AccountingType {
	case DoubleEntry:
		income, expenses = dd.AccrualAdjustment, dd.ExpenseAdjustment
	case SingleEntry, FlatRate:
		income, expenses = dd.FXIncomeAdjustment, dd.FXExpenseAdjustment
	default:
		return annual, current
	}
	annual = annual.adjusted(income, expenses)
	if dd.AdjustmentMonth <= opts.Months {
		current = current.adjusted(income, expenses)
	}
	return annual, current
}

func (e earnings) adjusted(income, expenses decimal.Money) earnings {
	e.income = decimal.Add(e.income, income.OrZero().Amount)
	e.expenses = decimal.Add(e.expenses, expenses.OrZero().Amount)
	return e
}

func (e earnings) profit(c Constants, rate int, opts EstimateOptions) (num.Amount, num.Amount) {
	expenses := e.expenses
	if opts.AccountingType == FlatRate {
		expenses = e.allowance(c, rate, opts.Deductions.RateShares)
	}
	return decimal.Sub(e.income, expenses), expenses
}

func (e earnings) allowance(c Constants, fallback int, parts []RateShare) num.Amount {
	receipts := map[int]num.Amount{}
	total := decimal.Zero()
	for _, part := range parts {
		receipts[part.Rate] = decimal.Add(receipts[part.Rate], part.Receipts.Amount)
		total = decimal.Add(total, part.Receipts.Amount)
	}
	available := decimal.Max(decimal.Zero(), e.income)
	if total.Compare(available) <= 0 {
		receipts[fallback] = decimal.Add(receipts[fallback], decimal.Sub(available, total))
	}
	if total.Compare(available) > 0 {
		shares := make([]decimal.PercentageShare, 0, len(receipts))
		for category, amount := range receipts {
			shares = append(shares, decimal.PercentageShare{Weight: amount, Percent: category, Limit: c.FlatRateCaps[category]})
		}
		return decimal.CappedPercentages(available, total, shares)
	}
	expenses := decimal.Zero()
	for category, amount := range receipts {
		deduction := decimal.Div(decimal.Mul(amount, decimal.Int(category)), hundred)
		expenses = decimal.Add(expenses, decimal.Min(deduction, c.FlatRateCaps[category]))
	}
	return expenses
}
