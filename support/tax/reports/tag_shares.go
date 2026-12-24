package reports

import (
	"sort"
	"strconv"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type TagSum struct {
	TagID        *int
	Income       decimal.Money
	Expenses     decimal.Money
	IncomeShare  decimal.Money
	ExpenseShare decimal.Money
}

const tagShareScale = 1

func tagShare(amount decimal.Money, total num.Amount) decimal.Money {
	if !amount.IsPositive() || !total.IsPositive() {
		return decimal.ZeroMoney()
	}
	return decimal.NewMoney(decimal.ProportionAt(decimal.Share{
		Amount: hundred, Part: amount.Amount, Total: total,
	}, tagShareScale))
}

func tagSums(l Ledger) []TagSum {
	type acc struct {
		id   *int
		i, e decimal.Money
	}
	sums := map[string]*acc{}
	bucket := func(e Entry) *acc {
		k := untaggedKey
		if e.TagID != nil {
			k = strconv.Itoa(*e.TagID)
		}
		a, ok := sums[k]
		if !ok {
			a = &acc{id: e.TagID, i: decimal.ZeroMoney(), e: decimal.ZeroMoney()}
			sums[k] = a
		}
		return a
	}
	for _, e := range l.Income {
		a := bucket(e)
		a.i = a.i.Plus(e.Amount)
	}
	for _, e := range l.Costs {
		a := bucket(e)
		a.e = a.e.Plus(e.Amount)
	}
	out := make([]TagSum, 0, len(sums))
	income, expenses := decimal.Zero(), decimal.Zero()
	for _, a := range sums {
		row := TagSum{TagID: a.id, Income: a.i.Round(), Expenses: a.e.Round()}
		income = decimal.Add(income, decimal.Max(row.Income.Amount, decimal.Zero()))
		expenses = decimal.Add(expenses, decimal.Max(row.Expenses.Amount, decimal.Zero()))
		out = append(out, row)
	}
	for i := range out {
		out[i].IncomeShare = tagShare(out[i].Income, income)
		out[i].ExpenseShare = tagShare(out[i].Expenses, expenses)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].TagID == nil || out[j].TagID == nil {
			return out[i].TagID == nil && out[j].TagID != nil
		}
		return out[i].Income.Plus(out[i].Expenses).Compare(out[j].Income.Plus(out[j].Expenses).Amount) > 0
	})
	return out
}
