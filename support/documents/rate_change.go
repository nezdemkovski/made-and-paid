package documents

import (
	"go.laravel.com/numeric"

	"app/models"
)

func (c Calculation) settlementLines() []models.DocumentLine {
	on := c.IssuedOn
	if c.TaxPointDate != nil {
		on = *c.TaxPointDate
	} else if c.Details != nil && c.Details.TaxPointDate != nil {
		on = *c.Details.TaxPointDate
	}
	if c.country() != "CZ" || on.Year < 2024 || !c.ChargeVat || c.ReverseCharge || c.SelfAssessed || len(c.Lines) != 1 || len(c.Advances) == 0 {
		return c.Lines
	}
	line := c.Lines[0]
	if line.VatRate.Cmp(numeric.FromInt(12)) != 0 || line.Quantity.Sign() <= 0 || line.UnitPrice.Sign() <= 0 {
		return c.Lines
	}
	historical := line
	historical.UnitPrice = numeric.Decimal{}
	current := false
	for _, a := range c.Advances {
		if len(a.VatRows) == 0 {
			continue
		}
		row := a.VatRows[0]
		if len(a.VatRows) != 1 || row.Base.Sign() <= 0 {
			return c.Lines
		}
		if row.Rate.Cmp(line.VatRate) == 0 {
			current = true
			continue
		}
		if current || row.Rate.Cmp(numeric.FromInt(10)) != 0 && row.Rate.Cmp(numeric.FromInt(15)) != 0 || historical.UnitPrice.Sign() != 0 && historical.VatRate.Cmp(row.Rate) != 0 {
			return c.Lines
		}
		historical.VatRate = row.Rate
		historical.UnitPrice = historical.UnitPrice.Add(row.Base)
		if c.VatPriceMode == models.VatPriceFromTotalWithVat {
			historical.UnitPrice = historical.UnitPrice.Add(row.Vat)
		}
	}
	if historical.UnitPrice.IsZero() {
		return c.Lines
	}
	amount := line.UnitPrice.Mul(line.Quantity)
	if historical.UnitPrice.Cmp(amount) >= 0 {
		historical.UnitPrice = line.UnitPrice
		return []models.DocumentLine{historical}
	}
	units := historical.UnitPrice.Div(line.UnitPrice, 3)
	if units.Mul(line.UnitPrice).Equal(historical.UnitPrice) {
		historical.Quantity = units
		historical.UnitPrice = line.UnitPrice
		line.Quantity = line.Quantity.Sub(units)
	} else {
		historical.Quantity = numeric.FromInt(1)
		line.Quantity = numeric.FromInt(1)
		line.UnitPrice = amount.Sub(historical.UnitPrice)
	}
	return []models.DocumentLine{historical, line}
}
