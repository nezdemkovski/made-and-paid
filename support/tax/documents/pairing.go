package documents

import (
	"app/support/tax/decimal"
	"github.com/invopop/gobl/num"
)

var paymentAdjustmentLimit = decimal.MustParse("1.99")

type PaymentMatch struct {
	Amount          num.Amount
	Remaining       num.Amount
	AllowAdjustment bool
}

func (p PaymentMatch) Matches() bool {
	difference := decimal.Sub(p.Remaining, p.Amount.Abs()).Abs()
	return difference.IsZero() || p.AllowAdjustment && difference.Compare(paymentAdjustmentLimit) <= 0
}

func (p PaymentMatch) Covers() bool {
	return p.Amount.Abs().Compare(p.Remaining) >= 0 || p.Matches()
}
