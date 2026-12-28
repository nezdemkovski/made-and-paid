package documents

import (
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/tax/decimal"
)

type czechRateChange struct {
	year   int
	former []int64
}

var czechRateChanges = []czechRateChange{
	{2024, []int64{10, 15}},
	{2027, []int64{21}},
}

func CzechFormerRate(supplied date.Date, a models.InvoiceAdvance, rate numeric.Decimal) bool {
	received := a.IssuedOn
	if a.ReceiptDate != nil {
		received = *a.ReceiptDate
	}
	return slices.ContainsFunc(czechRateChanges, func(change czechRateChange) bool {
		return supplied.Year >= change.year && received.Year < change.year && slices.ContainsFunc(change.former, func(r int64) bool { return rate.Equal(numeric.FromInt(r)) })
	})
}

func (c Calculation) settlementLines() []models.DocumentLine {
	on := c.IssuedOn
	if c.TaxPointDate != nil {
		on = *c.TaxPointDate
	} else if c.Details != nil && c.Details.TaxPointDate != nil {
		on = *c.Details.TaxPointDate
	}
	if c.country() != "CZ" || !c.ChargeVat || c.ReverseCharge || c.SelfAssessed || len(c.Lines) != 1 || len(c.Advances) == 0 {
		return c.Lines
	}
	line := c.Lines[0]
	if line.VatRate.Cmp(numeric.FromInt(12)) != 0 || line.Quantity.Sign() <= 0 || line.UnitPrice.Sign() <= 0 {
		return c.Lines
	}
	historical := line
	covered := decimal.Zero()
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
		if current || !CzechFormerRate(on, a, row.Rate) || !covered.IsZero() && historical.VatRate.Cmp(row.Rate) != 0 {
			return c.Lines
		}
		historical.VatRate = row.Rate
		base, baseErr := money.ToAmount(row.Base)
		vat, vatErr := money.ToAmount(row.Vat)
		if baseErr != nil || vatErr != nil {
			return c.Lines
		}
		covered = decimal.Add(covered, base)
		if c.VatPriceMode == models.VatPriceFromTotalWithVat {
			covered = decimal.Add(covered, vat)
		}
	}
	if covered.IsZero() {
		return c.Lines
	}
	price, priceErr := money.ToAmount(money.Trim(line.UnitPrice))
	qty, qtyErr := money.ToAmount(money.Trim(line.Quantity))
	if priceErr != nil || qtyErr != nil {
		return c.Lines
	}
	amount := price.Upscale(qty.Exp()).Multiply(qty)
	if covered.Compare(amount) >= 0 {
		return []models.DocumentLine{historical}
	}
	units := decimal.ProportionAt(decimal.Share{Amount: decimal.Int(1), Part: covered, Total: price}, decimal.QuantityScale)
	if price.Upscale(units.Exp()).Multiply(units).Compare(covered) == 0 {
		historical.Quantity = money.FromAmount(units)
		line.Quantity = money.FromAmount(decimal.Sub(qty, units))
	} else {
		historical.Quantity = numeric.FromInt(1)
		historical.UnitPrice = money.FromAmount(covered)
		line.Quantity = numeric.FromInt(1)
		line.UnitPrice = money.FromAmount(decimal.Sub(amount, covered))
	}
	return []models.DocumentLine{historical, line}
}
