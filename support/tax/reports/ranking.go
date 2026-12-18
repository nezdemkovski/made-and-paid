package reports

import (
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type RankingInvoice struct {
	Currency             currency.Code
	TotalLocal, VATLocal num.Amount
	Total, Payable       num.Amount
	Advance              Conversion
}

func (i RankingInvoice) Customer() decimal.Money {
	net := decimal.NewMoney(decimal.Sub(i.TotalLocal, i.VATLocal)).In(i.Currency)
	i.Advance.Currency = i.Currency
	return net.Minus(LocalAmount(i.Advance))
}

func (i RankingInvoice) Debtor() decimal.Money {
	net := decimal.NewMoney(decimal.Sub(i.TotalLocal, i.VATLocal)).In(i.Currency)
	if i.Total.IsZero() {
		return net
	}
	net.Amount = decimal.ProportionAt(decimal.Share{Amount: net.Amount, Part: i.Payable, Total: i.Total}, net.Scale())
	return net
}
