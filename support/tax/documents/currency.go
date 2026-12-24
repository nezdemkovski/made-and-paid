package documents

import (
	"fmt"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func localTotals(inv *bill.Invoice, to currency.Code, opts Options) (country.LocalTotals, error) {
	if opts.LocalTotals != nil {
		if totals, ok, err := opts.LocalTotals(regimeCountry(inv), inv, to); ok || err != nil {
			return totals, err
		}
	}
	converted, err := inv.ConvertInto(to)
	if err != nil {
		return country.LocalTotals{}, err
	}
	return localTotalsWithRounding(inv, to, converted.Totals)
}

func localTotalsWithRounding(inv *bill.Invoice, to currency.Code, t *bill.Totals) (country.LocalTotals, error) {
	payable := t.Payable
	if inv.Totals.Rounding != nil {
		rounding := currency.Convert(inv.ExchangeRates, inv.Currency, to, *inv.Totals.Rounding)
		if rounding == nil {
			return country.LocalTotals{}, fmt.Errorf("no exchange rate from %s to %s", inv.Currency, to)
		}
		payable = decimal.Add(payable, *rounding)
	}
	return country.LocalTotals{Taxes: t.Taxes, Sum: t.Total, Tax: t.Tax, Payable: payable}, nil
}

func (opts Options) localCurrency(inv *bill.Invoice) currency.Code {
	if opts.LocalCurrency != "" {
		return opts.LocalCurrency
	}
	return inv.RegimeDef().GetCurrency()
}

func exchangeRates(inv *bill.Invoice, opts Options) []*currency.ExchangeRate {
	local := opts.localCurrency(inv)
	if opts.ExchangeRate.IsZero() || local == "" || inv.Currency == "" || inv.Currency == local {
		return nil
	}
	return []*currency.ExchangeRate{{From: inv.Currency, To: local, Amount: opts.ExchangeRate}}
}
