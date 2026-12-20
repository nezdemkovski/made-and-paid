package documents

import (
	"context"
	"fmt"
	"sync"

	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/tax"
	taxdocs "app/support/tax/documents"
	"app/support/tax/regimes"
)

var Registry = sync.OnceValue(tax.NewRegistry)

func exchangeRate(c Calculation) (num.Amount, error) {
	rate, err := money.ToAmount(money.Trim(orOne(c.ExchangeRate)))
	if err != nil {
		return num.Amount{}, fmt.Errorf("documents: exchange rate: %w", err)
	}
	return rate, nil
}

func taxOptions(c Calculation) (taxdocs.Options, error) {
	rate, err := exchangeRate(c)
	if err != nil {
		return taxdocs.Options{}, err
	}
	opts := taxdocs.Options{
		RoundTotal:   c.RoundTotal,
		ExchangeRate: rate,
		Validate:     c.Validate,
		UnitNames:    make([]string, 0, len(c.Lines)),
		UnitKey:      Registry().UnitKey,
	}
	if c.Validate {
		opts.Tolerated = issuable
	}
	for _, l := range c.Lines {
		opts.UnitNames = append(opts.UnitNames, l.UnitName)
	}
	return opts, nil
}

func orOne(d numeric.Decimal) numeric.Decimal {
	if d.IsZero() {
		return numeric.FromInt(1)
	}
	return d
}

func Calculate(ctx context.Context, c Calculation) (Totals, error) {
	if len(c.Lines) == 0 {
		local := c.Currency
		if country := c.country(); country != "" {
			local = regimes.Currency(country)
		}
		return scaledTotals(Totals{VatRows: []models.VatRow{}, LineSummaries: []models.LineSummary{}}, c.Currency, local)
	}
	originalLines := c.Lines
	c.Lines = c.settlementLines()
	inv, err := pricingInvoice(ctx, c)
	if err != nil {
		return Totals{}, err
	}
	opts, err := taxOptions(c)
	if err != nil {
		return Totals{}, err
	}
	if country := c.country(); country != "" {
		opts.LocalCurrency = currency.Code(regimes.Currency(country))
	}
	opts.LocalTotals = Registry().LocalTotals
	calc, err := taxdocs.CalculateOwned(inv, opts)
	if err != nil {
		return Totals{}, refusedFor(c.Supplier, err, blocksIssuing)
	}
	advances, err := taxAdvances(c.Advances)
	if err != nil {
		return Totals{}, err
	}
	after, err := balancesAfterAdvances(calc, advances, opts.LocalCurrency)
	if err != nil {
		return Totals{}, refusedFor(c.Supplier, err, blocksIssuing)
	}
	totals := totalsOf(calc, c.SelfAssessed, after)
	if len(c.Lines) != len(originalLines) {
		totals.LineSummaries = []models.LineSummary{settlementSummary(calc.Invoice.Totals.Total, calc.Invoice.Totals.Tax, originalLines[0], c.VatPriceMode == models.VatPriceFromTotalWithVat)}
	}
	document := string(calc.Invoice.Currency)
	local := document
	if calc.Foreign {
		local = string(opts.LocalCurrency)
	}
	return scaledTotals(totals, document, local)
}
