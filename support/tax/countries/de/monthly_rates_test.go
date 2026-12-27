package de

import (
	"strings"
	"testing"
	"time"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
)

func TestPublishedMonthlyRatesKeepForeignUnitsPerEuro(t *testing.T) {
	provider := Germany{}
	for month, publication := range monthlyQuotes {
		day, err := date.Parse(month + "-01")
		if err != nil || !strings.HasPrefix(publication.Source, "https://www.bundesfinanzministerium.de/") || len(publication.Quotes) < 25 {
			t.Fatalf("invalid publication for %s", month)
		}
		for code, raw := range publication.Quotes {
			if _, ok := provider.MonthlyRate(day, publication.PublishedOn.AddDays(-1), "EUR", code); ok {
				t.Errorf("%s %s was available before publication", code, month)
			}
			rate, ok := provider.MonthlyRate(day, publication.PublishedOn, "EUR", code)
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
		if _, ok := provider.MonthlyRate(date.Date{Year: tc.year, Month: time.Month(tc.month), Day: 1}, date.Date{Year: 2027, Month: 1, Day: 1}, "EUR", tc.code); ok {
			t.Errorf("unpublished quote for %v", tc)
		}
	}
}

func TestMalformedMonthlyPublicationStopsLoading(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("accepted a numeric quote in a string-valued publication")
		}
	}()
	mustLoadMonthlyQuotes([]byte(`{"2026-01":{"quotes":{"USD":1.25}}}`))
}

func TestMonthlyPublicationRejectsInvalidQuotes(t *testing.T) {
	for _, raw := range []string{"bad", "0", "-1.25"} {
		p := publication{Quotes: map[string]string{"USD": raw}}
		if amount, ok := p.quote("USD"); ok || !amount.IsZero() {
			t.Errorf("quote %q returned %v, %v", raw, amount, ok)
		}
	}
}
