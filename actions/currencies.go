package actions

import (
	"context"
	"slices"
	"strings"

	"github.com/invopop/gobl/currency"
	"go.laravel.com/validation"

	"app/models"
)

func CurrencyOptions(ctx context.Context) []string {
	local := CountryCurrency(currentCountry(ctx))
	index := slices.Index(models.Currencies, local)
	if index <= 0 {
		return models.Currencies
	}
	options := slices.Clone(models.Currencies)
	copy(options[1:], options[:index])
	options[0] = local
	return options
}

func KnownCurrency(code string) bool {
	return code != "" && currency.Get(currency.Code(strings.ToUpper(code))) != nil
}

func ValidCurrency(_ context.Context, field validation.Field) error {
	if field.Empty() || KnownCurrency(field.String()) {
		return nil
	}
	return field.Fail("The :attribute is not a known currency.")
}
