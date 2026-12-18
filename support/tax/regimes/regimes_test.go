package regimes

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/invopop/gobl/cal"
)

func TestVATRates(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		country  string
		day      cal.Date
		currency string
		rates    string
		count    int
	}{
		{name: "Czech rates of the day", country: "CZ", day: cal.MakeDate(2026, time.December, 1), currency: "CZK", rates: "[21.0% 12.0%]", count: 2},
		{name: "Czech rates valid on an earlier day", country: "CZ", day: cal.MakeDate(2023, time.June, 1), currency: "CZK", rates: "[21.0% 15.0%]", count: 2},
		{name: "another country, standard rate first", country: "DE", day: cal.MakeDate(2026, time.December, 1), currency: "EUR", rates: "[19%]", count: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r, err := Find(tc.country)
			if err != nil {
				t.Fatal(err)
			}
			rates := r.VATRates(tc.day)
			if len(rates) < tc.count {
				t.Fatalf("rates %v", rates)
			}
			var got []string
			for _, p := range rates[:tc.count] {
				got = append(got, p.String())
			}
			if r.Currency != tc.currency || fmt.Sprint(got) != tc.rates {
				t.Fatalf("currency %s rates %v", r.Currency, got)
			}
		})
	}
}

func TestFindRefusesAnUnknownCountry(t *testing.T) {
	t.Parallel()
	if _, err := Find("XX"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err %v", err)
	}
}

func TestLocation(t *testing.T) {
	t.Parallel()
	for country, zone := range map[string]string{"CZ": "Europe/Prague", "SK": "Europe/Bratislava", "US": "America/Chicago"} {
		r, err := Find(country)
		if err != nil {
			t.Fatal(err)
		}
		if got := r.Location().String(); got != zone {
			t.Fatalf("%s: location %s, want %s", country, got, zone)
		}
	}
}

func TestCurrencyForCountriesWithAndWithoutTaxRules(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]string{"DE": "EUR", "CZ": "CZK", "IS": "ISK", "JP": "JPY", "MR": "MRU", "VE": "VES", "SL": "SLE"} {
		if got := Currency(code); got != want {
			t.Errorf("%s: got %s, want %s", code, got, want)
		}
	}
}
