package documents

import (
	"errors"
	"fmt"

	"github.com/invopop/gobl/currency"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	taxdocs "app/support/tax/documents"
)

type RateAmount struct {
	Rate   numeric.Decimal
	Amount numeric.Decimal
}

func SplitPayment(code string, amount numeric.Decimal, rows []models.VatRow) ([]RateAmount, error) {
	a, err := money.ToAmount(amount)
	if err != nil {
		return nil, fmt.Errorf("documents: split amount: %w", err)
	}
	rates := make([]taxdocs.RateRow, 0, len(rows))
	for _, r := range rows {
		p, rateErr := money.ToPercentage(r.Rate)
		base, baseErr := money.ToAmount(r.Base)
		vat, vatErr := money.ToAmount(r.Vat)
		if err := errors.Join(rateErr, baseErr, vatErr); err != nil {
			return nil, err
		}
		rates = append(rates, taxdocs.RateRow{Percent: p, Base: base, VAT: vat})
	}
	parts, err := taxdocs.SplitPayment(taxdocs.SplitOptions{Currency: currency.Code(code), Amount: a, Rates: rates})
	if err != nil {
		return nil, err
	}
	out := make([]RateAmount, 0, len(parts))
	for _, p := range parts {
		out = append(out, RateAmount{Rate: money.FromPercentage(p.Percent), Amount: money.FromAmount(p.Amount)})
	}
	return out, nil
}
