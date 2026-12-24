package reports

import "app/support/tax/decimal"

type ExpenseCost struct {
	Total, VAT               decimal.Money
	ReverseCharge, Payer     bool
	BusinessUse, Coefficient int
}

func (e ExpenseCost) Ceiling() decimal.Money {
	limit := e.Total
	if e.ReverseCharge {
		limit = limit.Plus(e.VAT)
	}
	if !e.Payer {
		return limit
	}
	recovered := e.VAT
	for _, percentage := range []int{e.BusinessUse, e.Coefficient} {
		recovered.Amount = decimal.ProportionAt(decimal.Share{
			Amount: recovered.Amount, Part: decimal.Int(percentage), Total: hundred,
		}, limit.Scale())
	}
	return limit.Minus(recovered)
}
