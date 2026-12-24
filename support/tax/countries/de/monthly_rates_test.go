package de

import (
	"strings"
	"testing"
	"time"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
)

func TestPublishedMonthlyRatesKeepForeignUnitsPerEuro(t *testing.T) {
	for month, publication := range monthlyQuotes {
		day, err := date.Parse(month + "-01")
		if err != nil || !strings.HasPrefix(publication.Source, "https://www.bundesfinanzministerium.de/") || len(publication.Quotes) < 25 {
			t.Fatalf("invalid publication for %s", month)
		}
		for code, raw := range publication.Quotes {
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
	}{{2025, 1, "USD"}, {2026, 13, "USD"}, {2026, 1, "RUB"}, {2026, 0, "CZK"}} {
		if _, ok := MonthlyRate(date.Date{Year: tc.year, Month: time.Month(tc.month), Day: 1}, tc.code); ok {
			t.Errorf("unpublished quote for %v", tc)
		}
	}
}
