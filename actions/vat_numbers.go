package actions

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/support/registries"
)

func ValidVatNo(country string) rule.Func {
	return func(_ context.Context, field validation.Field) error {
		if field.Empty() {
			return nil
		}
		if _, err := registries.ParseVatNo(country, field.String()); err != nil {
			return field.Fail("The :attribute is not a valid VAT number.")
		}
		return nil
	}
}
