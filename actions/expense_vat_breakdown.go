package actions

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/invopop/gobl/l10n"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/money"
	"app/support/tax/countries/cz/vat"
	"app/support/tax/country"
	"app/support/tax/decimal"
)

var errVATBreakdown = apierr.BadRequest("VAT_BREAKDOWN_INVALID", "Check the domestic reverse-charge codes and the split by VAT rate.")

func expenseVATBreakdown(ctx context.Context, calc documents.Calculation, total documents.Totals, defaultCode string, local string) (any, error) {
	if !slices.ContainsFunc(calc.Lines, func(l models.DocumentLine) bool { return l.VATRCCode != "" }) {
		return nil, nil
	}
	if calc.Regime != l10n.CZ.String() {
		return nil, ErrCountryUnsupported.On("lines")
	}
	if !calc.SelfAssessed || calc.Currency != local || ValueOr(calc.Supplier.Country, "") != calc.Regime || !vat.ValidFilingID(ValueOr(calc.Supplier.VatNo, "")) {
		return nil, errVATBreakdown.On("lines")
	}
	groups := make(map[string][]models.DocumentLine)
	var codes []string
	for _, l := range calc.Lines {
		code := cmp.Or(l.VATRCCode, strings.TrimSpace(defaultCode))
		if code == "" {
			return nil, errVATBreakdown.On("reverse_charge_code")
		}
		if l.VatRate.Sign() <= 0 {
			return nil, errVATBreakdown.On("lines")
		}
		if _, ok := groups[code]; !ok {
			codes = append(codes, code)
		}
		groups[code] = append(groups[code], l)
	}
	type pair struct{ base, tax numeric.Decimal }
	balance := make(map[string]pair)
	for _, r := range total.VatRows {
		balance[money.Plain(r.Rate)] = pair{r.BaseLocal, r.VatLocal}
	}
	var parts []country.VATCodeBase
	for _, code := range codes {
		calc.Lines = groups[code]
		sub, err := documents.Calculate(ctx, calc)
		if err != nil {
			return nil, err
		}
		for _, r := range sub.VatRows {
			rate, err := money.ToPercentage(r.Rate)
			if err != nil {
				return nil, err
			}
			key := money.Plain(r.Rate)
			b := balance[key]
			balance[key] = pair{b.base.Sub(r.BaseLocal), b.tax.Sub(r.VatLocal)}
			parts = append(parts, country.VATCodeBase{Code: code, Rate: rate, Base: decimal.FromNumeric(r.BaseLocal), VAT: decimal.FromNumeric(r.VatLocal)})
		}
	}
	for _, b := range balance {
		if !b.base.IsZero() || !b.tax.IsZero() {
			return nil, errVATBreakdown.On("lines")
		}
	}
	return db.NewJSON(parts), nil
}
