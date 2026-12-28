package de

import (
	"context"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"

	"app/models"
	"app/support/tax/country"
)

func (Germany) ExchangeRateSource() string { return "Deutsche Bundesbank" }

func (Germany) MonthlyRate(ctx context.Context, day date.Date, local, foreign string) (num.Amount, error) {
	if local != "EUR" {
		return num.Amount{}, country.ErrNoExchangeRate
	}
	quote, err := MonthlyQuote(ctx, day, foreign)
	if err != nil {
		return num.Amount{}, err
	}
	return num.MakeAmount(1, 0).Rescale(16).Divide(quote), nil
}

func MonthlyQuote(ctx context.Context, day date.Date, foreign string) (num.Amount, error) {
	first := date.Date{Year: day.Year, Month: day.Month, Day: 1}
	if models.Today(ctx).Before(first.AddMonths(1)) {
		return num.Amount{}, country.ErrNoExchangeRate
	}
	return monthlyAverages.quoteOn(ctx, foreign, first)
}
