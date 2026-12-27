package de

import (
	"context"

	"go.laravel.com/date"

	"app/models"
	"app/support/tax/country"
	"app/support/tax/ecb"
)

func (Germany) PaymentRateOn(ctx context.Context, currency string, day date.Date) (country.PaymentRate, error) {
	return ecb.RateOn(ctx, currency, day, models.Today(ctx))
}
