package actions

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/support/documents"
	"app/support/tax/country"
)

var reverseChargeCode = rule.Regex(`^[0-9][0-9A-Za-z]{0,2}$`)

func paymentReferenceOf(ctx context.Context) country.PaymentReference {
	return documents.Registry().Profile(currentCountry(ctx)).PaymentReference
}

var paymentReferenceLength = rule.Func(func(ctx context.Context, field validation.Field) error {
	return rule.Max(paymentReferenceOf(ctx).MaxLength).Validate(ctx, field)
})

var paymentReferencePattern = rule.Func(func(ctx context.Context, field validation.Field) error {
	if pattern := paymentReferenceOf(ctx).Pattern; pattern != "" {
		return rule.Regex(pattern).Validate(ctx, field)
	}
	return nil
})
