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
	Tolerated     func(error) bool
	UnitNames     []string
	UnitKey       func(country, name string) (cbc.Key, bool)
	LocalTotals   func(country string, inv *bill.Invoice, to currency.Code) (country.LocalTotals, bool, error)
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
	if inv.Tax != nil && inv.Tax.PricesInclude == tax.CategoryVAT && inv.Tax.Rounding.IsEmpty() {
		inv.Tax.Rounding = tax.RoundingRuleCurrency
	}
	if err := setUnits(inv, opts); err != nil {
		return nil, err
	}
	if rates := exchangeRates(inv, opts); rates != nil {
		inv.ExchangeRates = rates
	}
	err := build(inv, opts)
	if err == nil && opts.RoundTotal && applyRounding(inv) {
		err = build(inv, opts)
	}
	if err != nil {
		return nil, &RefusedError{Err: err}
	}
	return inv, nil
}

func applyRounding(inv *bill.Invoice) bool {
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
		return false
	}
	return true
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

func build(inv *bill.Invoice, opts Options) error {
	if !opts.Validate {
		return inv.Calculate()
	}
	env, err := gobl.Envelop(inv)
	if err != nil {
		return err
	}
	if err := env.Validate(); err != nil && (opts.Tolerated == nil || !opts.Tolerated(err)) {
		return err
	}
	return nil
}
