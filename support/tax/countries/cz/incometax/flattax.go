package incometax

import (
	"app/support/tax/country"
	"app/support/tax/decimal"
)

func (a advances) flatTaxRows(c Constants, band FlatTaxBand, eetOff bool, months int) []EstimateRow {
	if band == "" {
		band = FirstBand
	}
	parts := c.FlatTax[band]
	if surcharge, ok := c.EETOffSurcharge[band]; ok && eetOff {
		parts[2] = decimal.Add(parts[2], surcharge)
	}
	elapsed, annual := 0, 0
	for _, payment := range a {
		if payment.OutsideFlatTax {
			continue
		}
		annual++
		if payment.Month <= months {
			elapsed++
		}
	}
	rows := make([]EstimateRow, 0, 3)
	for i, levy := range []country.Levy{country.LevySocial, country.LevyHealth, country.LevyIncomeTax} {
		rows = append(rows, a.row(levyDue{
			kind: levy, due: decimal.Mul(parts[i], decimal.Int(elapsed)), annual: decimal.Mul(parts[i], decimal.Int(annual)),
		}, months))
	}
	return rows
}
