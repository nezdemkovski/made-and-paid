package reports

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type PaymentCost struct {
	Cost          decimal.Money
	DocumentTotal num.Amount
}

func (cost PaymentCost) ShareAfter(previous, payment num.Amount) decimal.Money {
	low, high := decimal.Zero(), cost.DocumentTotal
	if high.IsNegative() {
		low, high = high, low
	}
	allocated := func(paid num.Amount) decimal.Money {
		paid = decimal.Max(low, decimal.Min(high, paid))
		return cost.Share(paid)
	}
	return allocated(decimal.Add(previous, payment)).Minus(allocated(previous))
}

func (cost PaymentCost) Share(payment num.Amount) decimal.Money {
	result := cost.Cost
	result.Amount = decimal.ProportionAt(decimal.Share{
		Amount: cost.Cost.Amount,
		Part:   payment,
		Total:  cost.DocumentTotal,
	}, result.Scale())
	return result
}
