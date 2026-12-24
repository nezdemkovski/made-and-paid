package vat

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

var (
	controlBandLimit  = num.MakeAmount(100_000_000_000_000, 0)
	controlTotalLimit = num.MakeAmount(10_000_000_000_000_000, 0)
)

func exceedsControlLimit(m decimal.Money, limit num.Amount) bool {
	value := m.RescaleDown(decimal.MoneyScale)
	return value.Compare(limit) >= 0 || value.Compare(limit.Negate()) <= 0
}

func (b Bands) exceedsControlLimit() bool {
	for _, band := range []BandAmount{b.B1, b.B2, b.B3} {
		if exceedsControlLimit(band.Base, controlBandLimit) || exceedsControlLimit(band.VAT, controlBandLimit) {
			return true
		}
	}
	return false
}

func (ks ControlStatement) validateAmounts() error {
	for _, row := range ks.A1 {
		if exceedsControlLimit(row.Base, controlBandLimit) {
			return invalidAmount()
		}
	}
	for _, row := range ks.A2 {
		if row.Bands.exceedsControlLimit() {
			return invalidAmount()
		}
	}
	for _, section := range [][]KhListed{ks.A4, ks.B1, ks.B2} {
		for _, row := range section {
			if row.Bands.exceedsControlLimit() {
				return invalidAmount()
			}
		}
	}
	if ks.A5.exceedsControlLimit() || ks.B3.exceedsControlLimit() {
		return invalidAmount()
	}
	for _, key := range controlKeys {
		if exceedsControlLimit(ks.C[key], controlTotalLimit) {
			return &country.InputError{Location: "filing.amount", Message: "The VAT amount exceeds the 16-digit limit."}
		}
	}
	return nil
}
