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
		{name: "Czech rates valid on an earlier day", country: "CZ", day: cal.MakeDate(2023, time.June, 1), currency: "CZK", rates: "[21.0% 15.0% 10.0%]", count: 3},
		{name: "US sales tax is not a VAT band", country: "US", day: cal.MakeDate(2026, time.December, 1), currency: "USD", rates: "[]", count: 0},
		{name: "another country, standard rate first", country: "DE", day: cal.MakeDate(2026, time.December, 1), currency: "EUR", rates: "[19%]", count: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r, err := Find(tc.country)
			if err != nil {
				t.Fatal(err)
			}
			rates := r.VATRates(tc.day)
			if len(rates) < tc.count || tc.count == 0 && len(rates) != 0 {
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

func TestCurrencyForCountriesWithAndWithoutTaxRules(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]string{"DE": "EUR", "CZ": "CZK", "IS": "ISK", "JP": "JPY", "MR": "MRU", "VE": "VES", "SL": "SLE"} {
		if got := Currency(code); got != want {
			t.Errorf("%s: got %s, want %s", code, got, want)
		}
	}
}

func TestCzechSecondReducedRateIsAvailableOnlyInItsHistoricalWindow(t *testing.T) {
	r, err := Find("CZ")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		on   cal.Date
		want bool
	}{
		{cal.MakeDate(2014, 12, 31), false}, {cal.MakeDate(2015, 1, 1), true}, {cal.MakeDate(2023, 12, 31), true}, {cal.MakeDate(2024, 1, 1), false},
	} {
		found := false
		for _, p := range r.VATRates(tc.on) {
			if p.Amount().MinimalString() == "10" {
				found = true
			}
		}
		if found != tc.want {
			t.Errorf("%s: second reduced rate available=%t", tc.on, found)
		}
	}
}

func TestCzechRateChangeUsesTheLocalDayAndUnknownRegionsDoNotClaimAFixedCurrency(t *testing.T) {
	t.Parallel()
	r, err := Find("CZ")
	if err != nil {
		t.Fatal(err)
	}
	utc := time.Date(2023, 12, 31, 23, 0, 0, 0, time.UTC)
	local := utc.In(r.Location())
	rates := r.VATRates(cal.MakeDate(local.Year(), local.Month(), local.Day()))
	if fmt.Sprint(rates) != "[21.0% 12.0%]" {
		t.Fatalf("rates at Czech midnight: %v", rates)
	}
	if code, known := DefaultCurrency("XX"); known || code != "EUR" {
		t.Fatalf("unknown jurisdiction %s, known=%t", code, known)
	}
}
