package reports

import (
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

const UnitPriceScale = 5

type Conversion struct {
	Amount, Rate num.Amount
	Currency     currency.Code
	Source       currency.Code
}

func LocalAmount(c Conversion) decimal.Money {
	value := decimal.Mul(c.Amount, c.Rate)
	return decimal.NewMoney(value).In(c.Currency).Round()
}

func LocalUnitPrice(c Conversion) decimal.Money {
	price := decimal.Mul(c.Amount, c.Rate)
	return decimal.NewMoney(price.Rescale(UnitPriceScale))
}

func LocalDealAmount(c Conversion) decimal.Money {
	const rateScale = 6
	c.Amount = decimal.NewMoney(c.Amount).In(c.Source).Round().Amount
	c.Rate = c.Rate.Rescale(rateScale)
	return LocalAmount(c)
}
