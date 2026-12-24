package inventory

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

func stockAmount(price decimal.Money, amount num.Amount) decimal.Money {
	price.Amount = amount
	return price.Round()
}

func SaleValue(stock decimal.Quantity, retail decimal.Money) decimal.Money {
	return stockAmount(retail, decimal.Mul(retail.OrZero().Amount, stock.Amount))
}

func (v Valuation) StocktakeValue(netUnitPrice decimal.Money) *decimal.Money {
	if v.PurchaseValue == nil || !v.Quantity.Amount.IsPositive() {
		return nil
	}
	proceeds := decimal.Mul(v.Quantity.Amount, netUnitPrice.Amount)
	return new(stockAmount(v.SaleValue, decimal.Min(v.PurchaseValue.Amount, proceeds)))
}

type movingAverage struct {
	quantity num.Amount
	cost     num.Amount
	average  *num.Amount
}

func (stock *movingAverage) receive(m Move) {
	stock.quantity = decimal.Add(stock.quantity, m.Quantity.Amount)
	receipt := decimal.Add(decimal.Mul(m.Quantity.Amount, m.Price.Amount), m.AcquisitionCost.OrZero().Amount)
	switch stock.quantity.Compare(m.Quantity.Amount) {
	case -1:
		stock.cost = decimal.Mul(stock.quantity, receipt.Upscale(ratioRoom).Divide(m.Quantity.Amount))
	case 0:
		stock.cost = receipt
	default:
		stock.cost = decimal.Add(stock.cost, receipt)
	}
	if stock.quantity.IsPositive() {
		stock.average = new(stock.cost.Upscale(ratioRoom).Divide(stock.quantity))
	}
}

func (stock *movingAverage) issue(m Move) {
	stock.quantity = decimal.Add(stock.quantity, m.Quantity.Amount)
	if stock.average != nil {
		stock.cost = decimal.Mul(stock.quantity, *stock.average)
	}
}

func (stock movingAverage) valuation(price decimal.Money) Valuation {
	v := Valuation{Quantity: decimal.NewQuantity(stock.quantity)}
	retail := price.OrZero().Amount
	v.SaleValue = SaleValue(v.Quantity, price)
	if stock.average != nil {
		v.AverageCost = new(stockAmount(price, *stock.average))
		v.PurchaseValue = new(stockAmount(price, decimal.Mul(stock.quantity, *stock.average)))
		marginAmount := decimal.Sub(retail, *stock.average)
		v.MarginAmount = new(stockAmount(price, marginAmount))
		if retail.IsPositive() {
			v.Margin = margin(marginAmount, retail)
		}
	}
	return v
}
