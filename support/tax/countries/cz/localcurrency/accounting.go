package localcurrency

import (
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"

	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/documents"
)

func AccountingVAT(inv *bill.Invoice, advances []country.Advance) (num.Amount, error) {
	var deductions []documents.RateRow
	claimed := decimal.Zero()
	for _, a := range advances {
		for i, r := range a.Rows {
			deductions = append(deductions, documents.RateRow{Percent: r.Rate, Base: r.Base.Amount, VAT: r.VAT.Amount})
			if i < len(a.LocalRows) {
				claimed = decimal.Add(claimed, a.LocalRows[i].VAT.Amount)
			} else if tax := currency.Convert(inv.ExchangeRates, inv.Currency, currency.CZK, r.VAT.Amount); tax != nil {
				claimed = decimal.Add(claimed, *tax)
			} else {
				return num.Amount{}, ErrNoExchangeRate
			}
		}
	}
	if len(deductions) == 0 {
		totals, err := Totals(inv, currency.CZK)
		return totals.Tax, err
	}
	billed := claimed
	for _, r := range documents.AfterDeductions(inv.Currency, vatRates(inv.Totals.Taxes), deductions) {
		balance := country.VATRow{Rate: r.Percent, Base: decimal.NewMoney(r.Base), VAT: decimal.NewMoney(r.VAT)}
		row, err := Settlement(inv, currency.CZK, balance, advances)
		if err != nil {
			return num.Amount{}, err
		}
		billed = decimal.Add(billed, row.VAT.Amount)
	}
	return billed, nil
}
