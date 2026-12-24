package reports

import "app/support/tax/decimal"

func UnpaidNet(total, vat, outstanding decimal.Money) decimal.Money {
	outstanding.Amount = decimal.ProportionAt(decimal.Share{
		Amount: total.Minus(vat).Amount, Part: outstanding.Amount, Total: total.Amount,
	}, outstanding.Scale())
	return outstanding
}
