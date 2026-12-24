package vat

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func (r Return) applyAnnualSettlement(s country.VATSettlement) {
	coefficient := s.Coefficient
	if coefficient >= 95 {
		coefficient = 100
	}
	_, mixed, claimed := r.rounded().deductions()
	whole := func(amount int64) decimal.Money { return decimal.NewMoney(num.MakeAmount(amount, 0)) }
	base := mixed.Plus(whole(s.PreviousBase))
	annual := decimal.NewMoney(decimal.ProportionAt(decimal.Share{
		Amount: base.Amount, Part: decimal.Int(coefficient), Total: decimal.Int(100),
	}, 0))
	r[LineSettlementCoefficient] = decimal.NewMoney(decimal.Int(coefficient))
	r[LineSettlementChange] = annual.Minus(whole(s.PreviousClaim)).Minus(claimed).Plus(whole(s.Adjustment))
}
