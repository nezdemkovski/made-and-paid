package documents

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type PaymentMatch struct {
	Amount          num.Amount
	Remaining       num.Amount
	AdjustmentLimit num.Amount
}

func (p PaymentMatch) Matches() bool {
	difference := decimal.Sub(p.Remaining, p.Amount.Abs()).Abs()
	return difference.Compare(p.AdjustmentLimit) <= 0
}

func (p PaymentMatch) Covers() bool {
	return p.Amount.Abs().Compare(p.Remaining) >= 0 || p.Matches()
}
