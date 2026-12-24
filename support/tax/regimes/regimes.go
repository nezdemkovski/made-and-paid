package regimes

import (
	"errors"
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	_ "github.com/invopop/gobl/regimes"
	"github.com/invopop/gobl/tax"
)

var ErrNotFound = errors.New("regimes: no GOBL regime")

type Regime struct {
	Country  string
	Currency string
	def      *tax.RegimeDef
}

func Find(country string) (*Regime, error) {
	def := tax.RegimeDefFor(l10n.Code(country))
	if def == nil {
		return nil, ErrNotFound
	}
	return &Regime{Country: def.Country.String(), Currency: def.Currency.String(), def: def}, nil
}

func (r *Regime) VATRates(day cal.Date) []num.Percentage {
	rates := []num.Percentage{}
	vat := r.def.CategoryDef(tax.CategoryVAT)
	if vat == nil {
		return rates
	}
	for _, rate := range vat.Rates {
		if v := rate.Value(day, tax.Extensions{}); v != nil && !v.Disabled {
			rates = append(rates, v.Percent)
		}
	}
	if r.Country == l10n.CZ.String() && day.Year >= 2015 && day.Year <= 2023 {
		rates = append(rates, num.MakePercentage(100, 3))
	}
	return rates
}

func (r *Regime) Location() *time.Location {
	return r.def.TimeLocation()
}
