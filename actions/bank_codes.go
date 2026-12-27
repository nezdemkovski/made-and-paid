package actions

import (
	"context"
	"strings"

	"github.com/invopop/gobl/pay"
	"go.laravel.com/validation"
)

func ValidIBAN(_ context.Context, field validation.Field) error {
	if field.Empty() || pay.IsIBAN.Check(strings.Join(strings.Fields(field.String()), "")) {
		return nil
	}
	return field.Fail("validation.iban")
}

func ValidBIC(_ context.Context, field validation.Field) error {
	if field.Empty() || pay.IsBIC.Check(strings.TrimSpace(field.String())) {
		return nil
	}
	return field.Fail("validation.bic")
}
