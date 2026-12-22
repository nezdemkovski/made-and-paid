package documents

import (
	"encoding/json"
	"fmt"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

const MetaKeyAdvanceKind cbc.Key = "kind"

type AdvanceKind string

const (
	AdvanceDeposit AdvanceKind = "deposit"
	AdvancePayment AdvanceKind = "payment"
)

type Options struct {
	LocalCurrency currency.Code
	RoundTotal    bool
	ExchangeRate  num.Amount
	Validate      bool
	UnitNames     []string
	UnitKey       func(country, name string) (cbc.Key, bool)
	LocalTotals   func(country string, inv *bill.Invoice, to currency.Code) (country.LocalTotals, bool, error)
}

type NetLine struct {
	Price num.Amount
	Sum   num.Amount
	Total num.Amount
}

type Calculation struct {
	Invoice    *bill.Invoice
	Foreign    bool
	Local      *country.LocalTotals
	Lines      []NetLine
	RateTotals []num.Amount
	VATRates   []*tax.RateTotal
}

func Prepare(document json.RawMessage, opts Options) (*bill.Invoice, error) {
	inv := new(bill.Invoice)
	if err := json.Unmarshal(document, inv); err != nil {
		return nil, &InputError{Message: "invalid invoice", Err: err}
	}
	return PrepareOwned(inv, opts)
}

func PrepareOwned(inv *bill.Invoice, opts Options) (*bill.Invoice, error) {
	if inv.Regime.IsEmpty() && inv.Supplier != nil && inv.Supplier.TaxID != nil {
		inv.SetRegime(inv.Supplier.TaxID.Country)
	}
	if err := setUnits(inv, opts); err != nil {
		return nil, err
	}
	if rates := exchangeRates(inv, opts); rates != nil {
		inv.ExchangeRates = rates
	}
	if err := build(inv, opts.Validate); err != nil {
		return nil, &RefusedError{Err: err}
	}
	if !opts.RoundTotal {
		return inv, nil
	}
	due := inv.Totals.Payable
	if inv.Totals.Due != nil {
		due = *inv.Totals.Due
	}
	if inv.Totals.Rounding != nil {
		due = decimal.Sub(due, *inv.Totals.Rounding)
	}
	rounding := decimal.Sub(due.Rescale(0), due)
	switch {
	case !rounding.IsZero():
		inv.Totals.Rounding = &rounding
	case inv.Totals.Rounding != nil:
		inv.Totals.Rounding = nil
	default:
		return inv, nil
	}
	if err := build(inv, opts.Validate); err != nil {
		return nil, &RefusedError{Err: err}
	}
	return inv, nil
}

func CalculateOwned(inv *bill.Invoice, opts Options) (*Calculation, error) {
	inv, err := PrepareOwned(inv, opts)
	if err != nil {
		return nil, err
	}
	c := &Calculation{Invoice: inv, VATRates: vatRates(inv), RateTotals: []num.Amount{}}
	if local := opts.localCurrency(inv); local != "" && inv.Currency != local {
		totals, err := localTotals(inv, local, opts)
		if err != nil {
			return nil, &RefusedError{Err: err}
		}
		c.Foreign, c.Local = true, &totals
	}
	if c.Lines, err = NetLines(inv); err != nil {
		return nil, err
	}
	for _, r := range c.VATRates {
		c.RateTotals = append(c.RateTotals, decimal.Add(r.Base, r.Amount))
	}
	return c, nil
}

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
	t := converted.Totals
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

func NetLines(inv *bill.Invoice) ([]NetLine, error) {
	net, err := withoutIncludedTaxes(inv)
	if err != nil {
		return nil, &RefusedError{Err: err}
	}
	lines := make([]NetLine, 0, len(net.Lines))
	for i, l := range net.Lines {
		line := NetLine{
			Price: *l.Item.Price,
			Sum:   *l.Sum,
			Total: lineTotal(inv, lineVersions{entered: inv.Lines[i], net: l}),
		}
		if vat := l.Taxes.Get(tax.CategoryVAT); net != inv && vat != nil && vat.Percent != nil {
			line.Sum = grossLineBase(inv, line.Total, *vat.Percent)
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func grossLineBase(inv *bill.Invoice, total num.Amount, rate num.Percentage) num.Amount {
	cur := inv.Currency.Def()
	return cur.Rescale(decimal.Div(total, decimal.Add(decimal.Int(1), rate.Base())))
}

func vatRates(inv *bill.Invoice) []*tax.RateTotal {
	if inv.Totals == nil || inv.Totals.Taxes == nil {
		return nil
	}
	if vat := inv.Totals.Taxes.Category(tax.CategoryVAT); vat != nil {
		return vat.Rates
	}
	return nil
}

func setUnits(inv *bill.Invoice, opts Options) error {
	if len(opts.UnitNames) == 0 {
		return nil
	}
	if len(opts.UnitNames) != len(inv.Lines) {
		return &InputError{
			Message: "unit_names do not match the lines",
			Err:     fmt.Errorf("%d unit names for %d lines", len(opts.UnitNames), len(inv.Lines)),
		}
	}
	if opts.UnitKey == nil {
		return nil
	}
	country := regimeCountry(inv)
	for i, l := range inv.Lines {
		if l == nil || l.Item == nil || l.Item.Unit != "" {
			continue
		}
		if key, ok := opts.UnitKey(country, opts.UnitNames[i]); ok {
			l.Item.Unit = key
		}
	}
	return nil
}

func regimeCountry(inv *bill.Invoice) string {
	if r := inv.GetRegime(); r != "" {
		return r.String()
	}
	if inv.Supplier != nil && inv.Supplier.TaxID != nil {
		return inv.Supplier.TaxID.Country.String()
	}
	return ""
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

func build(inv *bill.Invoice, validate bool) error {
	if !validate {
		return inv.Calculate()
	}
	env, err := gobl.Envelop(inv)
	if err != nil {
		return err
	}
	return env.Validate()
}

type lineVersions struct {
	entered *bill.Line
	net     *bill.Line
}

func lineTotal(inv *bill.Invoice, l lineVersions) num.Amount {
	cur := inv.Currency.Def()
	if inv.Tax != nil && inv.Tax.PricesInclude != "" {
		return cur.Rescale(*l.entered.Sum)
	}
	total := *l.net.Sum
	if vat := l.net.Taxes.Get(tax.CategoryVAT); vat != nil && vat.Percent != nil {
		total = decimal.Add(total, decimal.Mul(total, vat.Percent.Base()))
	}
	return cur.Rescale(total)
}

func withoutIncludedTaxes(inv *bill.Invoice) (*bill.Invoice, error) {
	if inv.Tax == nil || inv.Tax.PricesInclude == "" {
		return inv, nil
	}
	data, err := json.Marshal(inv)
	if err != nil {
		return nil, fmt.Errorf("copy invoice: %w", err)
	}
	cp := new(bill.Invoice)
	if err := json.Unmarshal(data, cp); err != nil {
		return nil, fmt.Errorf("copy invoice: %w", err)
	}
	if err := cp.RemoveIncludedTaxes(); err != nil {
		return nil, err
	}
	return cp, nil
}
