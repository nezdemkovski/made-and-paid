package reports

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type SelfAssessedCost struct {
	UnrecoverableVAT num.Amount
	DocumentTotal    num.Amount
}

func (cost SelfAssessedCost) ShareAfter(previous, payment decimal.Money) decimal.Money {
	low, high := decimal.Zero(), cost.DocumentTotal
	if high.IsNegative() {
		low, high = high, low
	}
	allocated := func(paid decimal.Money) decimal.Money {
		paid.Amount = decimal.Max(low, decimal.Min(high, paid.Amount))
		return cost.Share(paid)
	}
	return allocated(previous.Plus(payment)).Minus(allocated(previous))
}

func (cost SelfAssessedCost) Share(payment decimal.Money) decimal.Money {
	payment.Amount = decimal.ProportionAt(decimal.Share{
		Amount: cost.UnrecoverableVAT,
		Part:   payment.Amount,
		Total:  cost.DocumentTotal,
	}, payment.Scale())
	return payment
}
