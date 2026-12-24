package reports

import "app/support/tax/decimal"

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
