package documents

import (
	"context"
	"fmt"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/numeric"

	"app/languages"
	"app/models"
	"app/support/apierr"
	"app/support/money"
	taxdocs "app/support/tax/documents"
)

var (
	ErrDiscountPercent = apierr.BadRequest("DISCOUNT_PERCENT_INVALID", "The discount must be above 0 and at most 100 percent").On("discount_percent")
	hundred            = numeric.FromInt(100)
)

type Discount struct {
	Regime    string
	IssuedOn  date.Date
	Currency  string
	Language  models.Language
	Lines     []models.DocumentLine
	ChargeVat bool
	Percent   numeric.Decimal
}

func DiscountLines(ctx context.Context, d Discount) ([]models.DocumentLine, error) {
	percent, err := money.ToPercentage(d.Percent)
	if err != nil || d.Percent.Sign() <= 0 || d.Percent.Cmp(hundred) > 0 {
		return nil, ErrDiscountPercent
	}
	out := []models.DocumentLine{}
	if len(d.Lines) == 0 {
		return out, nil
	}
	c := Calculation{
		Regime: d.Regime, IssuedOn: d.IssuedOn, Currency: d.Currency, Lines: d.Lines,
		ChargeVat: d.ChargeVat, VatPriceMode: models.VatPriceWithoutVat,
	}
	inv, err := pricingInvoice(ctx, c)
	if err != nil {
		return nil, err
	}
	amounts, err := taxdocs.DiscountOwned(taxdocs.DiscountOptions{Invoice: inv, ExchangeRate: num.MakeAmount(1, 0), Percent: percent})
	if err != nil {
		return nil, refused(err)
	}
	ctx = languages.In(ctx, d.Language.Tag())
	style := styleOf(d.Language)
	for _, a := range amounts {
		rate := money.FromPercentage(a.Percent)
		name := fmt.Sprintf("%s %s %%", lang.Get(ctx, "documents.discount"), style.number(d.Percent, 0, 6))
		if len(amounts) > 1 {
			name = fmt.Sprintf("%s (%s %s %%)", name, lang.Get(ctx, "documents.vat"), style.number(rate, 0, 6))
		}
		out = append(out, models.DocumentLine{
			Name: name, Quantity: numeric.FromInt(1), UnitPrice: money.FromAmount(a.Amount), VatRate: rate,
		})
	}
	return out, nil
}
