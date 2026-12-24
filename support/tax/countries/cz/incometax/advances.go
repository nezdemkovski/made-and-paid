package incometax

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

type Advance struct {
	Month           int
	Social          decimal.Money
	Health          decimal.Money
	IncomeTax       decimal.Money
	SideActivity    bool
	Inactive        bool
	InsuredLeave    bool
	HealthMinimum   *bool
	PensionDiscount bool
	OutsideFlatTax  bool
}

type advances []Advance

func advancesByMonth(list []Advance) advances {
	out := make(advances, monthsInYear)
	for i := range out {
		out[i] = Advance{Month: i + 1, Social: decimal.ZeroMoney(), Health: decimal.ZeroMoney(), IncomeTax: decimal.ZeroMoney()}
	}
	for _, a := range list {
		if a.Month >= 1 && a.Month <= monthsInYear {
			out[a.Month-1] = a
		}
	}
	return out
}

func (a advances) paid(levy country.Levy, months int) decimal.Money {
	s := decimal.Zero()
	for _, x := range a[:months] {
		s = decimal.Add(s, x.of(levy).OrZero().Amount)
	}
	return decimal.NewMoney(s.Rescale(decimal.MoneyScale))
}

func (a Advance) of(levy country.Levy) decimal.Money {
	switch levy {
	case country.LevySocial:
		return a.Social
	case country.LevyHealth:
		return a.Health
	}
	return a.IncomeTax
}

type levyDue struct {
	kind   country.Levy
	due    num.Amount
	annual num.Amount
}

func (a advances) row(l levyDue, months int) EstimateRow {
	p := a.paid(l.kind, months)
	return EstimateRow{
		Kind: l.kind, Due: decimal.NewMoney(l.due.Rescale(decimal.MoneyScale)), Paid: p,
		Balance:      decimal.NewMoney(decimal.Sub(l.due, p.Amount).Rescale(decimal.MoneyScale)),
		Difference:   decimal.NewMoney(decimal.Sub(p.Amount, l.due).Rescale(decimal.MoneyScale)),
		Underpayment: decimal.NewMoney(decimal.Max(decimal.Zero(), decimal.Sub(l.annual, a.paid(l.kind, monthsInYear).Amount)).Rescale(decimal.MoneyScale)),
	}
}
