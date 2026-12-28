package de

import (
	"context"
	"time"

	"go.laravel.com/date"

	"app/models"
	"app/support/tax/calendar"
	"app/support/tax/country"
)

func (Germany) PaymentRateOn(ctx context.Context, currency string, day date.Date) (country.PaymentRate, error) {
	if day.After(models.Today(ctx)) || day.Year < 2002 {
		return country.PaymentRate{}, country.ErrNoExchangeRate
	}
	for targetClosed(day) {
		day = day.AddDays(-1)
	}
	quote, err := dailyReferences.quoteOn(ctx, currency, day)
	if err != nil {
		return country.PaymentRate{}, err
	}
	return country.PaymentRate{Provider: "ECB", PublishedOn: day, UnitsPerEuro: quote}, nil
}

func targetClosed(day date.Date) bool {
	if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
		return true
	}
	switch day.Format("01-02") {
	case "01-01", "05-01", "12-25", "12-26":
		return true
	}
	switch date.Of(calendar.EasterSunday(day.Year)).DaysUntil(day) {
	case -2, 1:
		return true
	}
	return false
}
