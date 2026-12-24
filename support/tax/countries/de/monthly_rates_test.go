package de

import (
	"testing"
	"time"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
)

func TestPublishedMonthlyRatesKeepForeignUnitsPerEuro(t *testing.T) {
	for code, months := range bmf2026 {
		for i, raw := range months {
			day := date.Date{Year: 2026, Month: time.Month(i + 1), Day: 1}
			rate, ok := MonthlyRate(day, code)
			foreign, err := num.AmountFromString(raw)
			if !ok || err != nil || !foreign.Multiply(rate).Rescale(8).Equals(num.MakeAmount(1, 0)) {
				t.Errorf("%s %s: %v", code, day, rate)
			}
		}
	}
	for _, tc := range []struct {
		year, month int
		code        string
	}{{2025, 1, "USD"}, {2026, 12, "USD"}, {2026, 1, "RUB"}, {2027, 1, "CZK"}} {
		if _, ok := MonthlyRate(date.Date{Year: tc.year, Month: time.Month(tc.month), Day: 1}, tc.code); ok {
			t.Errorf("unpublished quote for %v", tc)
		}
	}
}
