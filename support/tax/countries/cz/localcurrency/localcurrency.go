package localcurrency

import (
	"errors"
	"fmt"
	"slices"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

var ErrNoExchangeRate = errors.New("localcurrency: no exchange rate")

func Settlement(inv *bill.Invoice, to currency.Code, balance country.VATRow, advances []country.Advance) (country.VATRow, error) {
	out := country.VATRow{Rate: balance.Rate, Base: decimal.ZeroMoney(), VAT: decimal.ZeroMoney()}
	add := func(base num.Amount) {
		out.Base = out.Base.Plus(decimal.NewMoney(base))
		out.VAT = out.VAT.Plus(decimal.NewMoney(to.Def().Rescale(balance.Rate.Of(base))))
	}
	left := balance.Base.Amount
	if left.IsNegative() {
		for _, a := range slices.Backward(advances) {
			for i, r := range a.Rows {
				if r.Rate.Compare(balance.Rate) != 0 || !r.Base.IsPositive() {
					continue
				}
				part := decimal.Min(left.Negate(), r.Base.Amount)
				if part.Compare(r.Base.Amount) == 0 && i < len(a.LocalRows) {
					out.Base = out.Base.Minus(a.LocalRows[i].Base)
					out.VAT = out.VAT.Minus(a.LocalRows[i].VAT)
				} else {
					if !a.ExchangeRate.IsPositive() {
						return country.VATRow{}, ErrNoExchangeRate
					}
					rate := currency.ExchangeRate{From: inv.Currency, To: to, Amount: a.ExchangeRate}
					add(rate.Convert(part.Negate()))
				}
				left = decimal.Add(left, part)
				if left.IsZero() {
					return out, nil
				}
			}
		}
	}
	if !left.IsZero() {
		base := currency.Convert(inv.ExchangeRates, inv.Currency, to, left)
		if base == nil {
			return country.VATRow{}, ErrNoExchangeRate
		}
		add(*base)
	}
	return out, nil
}

func Totals(inv *bill.Invoice, to currency.Code) (country.LocalTotals, error) {
	if inv.Totals == nil {
		return country.LocalTotals{}, errors.New("localcurrency: the invoice is not calculated")
	}
	convert := func(a num.Amount) (num.Amount, error) {
		c := currency.Convert(inv.ExchangeRates, inv.Currency, to, a)
		if c == nil {
			return num.Amount{}, fmt.Errorf("%w from %s to %s", ErrNoExchangeRate, inv.Currency, to)
		}
		return *c, nil
	}
	cur := to.Def()
	t := inv.Totals
	out := country.LocalTotals{Sum: cur.Zero(), Tax: cur.Zero()}
	covered := inv.Currency.Def().Zero()
	var rates []*tax.RateTotal
	for _, r := range vatRates(t.Taxes) {
		base, err := convert(r.Base)
		if err != nil {
			return country.LocalTotals{}, err
		}
		amount := cur.Zero()
		if r.Percent != nil {
			amount = cur.Rescale(r.Percent.Of(base))
		}
		rates = append(rates, &tax.RateTotal{Country: r.Country, Key: r.Key, Ext: r.Ext, Percent: r.Percent, Base: base, Amount: amount})
		covered = decimal.Add(covered, r.Base)
		out.Sum = decimal.Add(out.Sum, base)
		out.Tax = decimal.Add(out.Tax, amount)
	}
	if rest := decimal.Sub(t.Total, covered); !rest.IsZero() {
		base, err := convert(rest)
		if err != nil {
			return country.LocalTotals{}, err
		}
		out.Sum = decimal.Add(out.Sum, base)
	}
	out.Payable = decimal.Add(out.Sum, out.Tax)
	if t.Rounding != nil {
		rounding, err := convert(*t.Rounding)
		if err != nil {
			return country.LocalTotals{}, err
		}
		out.Payable = decimal.Add(out.Payable, rounding)
	}
	if len(rates) > 0 {
		out.Taxes = &tax.Total{Categories: []*tax.CategoryTotal{{Code: tax.CategoryVAT, Rates: rates, Amount: out.Tax}}, Sum: out.Tax}
	}
	return out, nil
}

func vatRates(t *tax.Total) []*tax.RateTotal {
	if t == nil {
		return nil
	}
	if vat := t.Category(tax.CategoryVAT); vat != nil {
		return vat.Rates
	}
	return nil
}
