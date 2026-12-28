package de_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/support/tax/countries/de"
	"app/support/tax/country"
)

const (
	averageColumns = "\ufeffDATAFLOW;BBK_STD_FREQ;BBK_STD_CURRENCY;BBK_ERX_PARTNER_CURRENCY;BBK_ERX_SERIES_TYPE;BBK_ERX_RATE_TYPE;BBK_ERX_SUFFIX;TIME_PERIOD;OBS_VALUE;BBK_DIFF;BBK_DIFF_Y\r\n"
	januaryUSD     = "BBK:BBEX3(1.0);M;USD;EUR;BB;AC;A02;2026-01;1.1738;0.2;13.4\r\n"
	unpublished    = "\ufeffDATAFLOW;BBK_STD_FREQ;BBK_STD_CURRENCY;BBK_ERX_PARTNER_CURRENCY;BBK_ERX_SERIES_TYPE;BBK_ERX_RATE_TYPE;BBK_ERX_SUFFIX;TIME_PERIOD;OBS_VALUE\r\n"
)

func ratesOn(t *testing.T, year int, month time.Month, day int, answers ...httpclienttest.Answer) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Env: config.NewEnv(map[string]string{"APP_ENV": "testing", "CACHE_STORE": "memory"})})
	client.TravelTo(time.Date(year, month, day, 12, 0, 0, 0, time.UTC))
	fake := httpclienttest.New(client).PreventStrayRequests()
	if len(answers) > 0 {
		fake.Respond("https://api.statistiken.bundesbank.de/rest/data/BBEX3/*", httpclienttest.NewSequence(answers...))
	}
	return client, fake
}

func TestMonthlyRateIsTheReciprocalOfTheBundesbankAverageAndIsRequestedOnce(t *testing.T) {
	client, fake := ratesOn(t, 2026, time.February, 1, httpclienttest.Text(averageColumns+januaryUSD))
	for _, day := range []int{1, 31} {
		rate, err := de.Germany{}.MonthlyRate(client.Context(), date.Date{Year: 2026, Month: time.January, Day: day}, "EUR", "USD")
		if err != nil || rate.String() != "0.8519338899301414" {
			t.Fatal(rate, err)
		}
	}
	fake.AssertSentCount(1)
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return r.URL == "https://api.statistiken.bundesbank.de/rest/data/BBEX3/M.USD.EUR.BB.AC.A02?detail=dataonly&endPeriod=2026-01&format=sdmx_csv&startPeriod=2026-01"
	})
}

func TestMonthlyRateIsNeverRequestedForAnOpenMonthOrAnotherLocalCurrency(t *testing.T) {
	client, fake := ratesOn(t, 2026, time.January, 31)
	for _, tc := range []struct {
		month time.Month
		local string
	}{{time.January, "EUR"}, {time.February, "EUR"}} {
		if _, err := (de.Germany{}).MonthlyRate(client.Context(), date.Date{Year: 2026, Month: tc.month, Day: 1}, tc.local, "USD"); !errors.Is(err, country.ErrNoExchangeRate) {
			t.Errorf("%+v: %v", tc, err)
		}
	}
	if _, err := (de.Germany{}).MonthlyRate(client.Context(), date.Date{Year: 2025, Month: time.December, Day: 1}, "CZK", "USD"); !errors.Is(err, country.ErrNoExchangeRate) {
		t.Error(err)
	}
	fake.AssertNothingSent()
}

func TestMonthlyRateIsRequestedAgainAfterAnOutageOrAMissingAverage(t *testing.T) {
	client, fake := ratesOn(t, 2026, time.February, 1,
		httpclienttest.Text(unpublished), httpclienttest.Status(http.StatusNotFound),
		httpclienttest.FailedConnection(), httpclienttest.Status(http.StatusServiceUnavailable),
		httpclienttest.Text(averageColumns+januaryUSD))
	day := date.Date{Year: 2026, Month: time.January, Day: 15}
	for i, missing := range []bool{true, true, false, false} {
		if _, err := de.MonthlyQuote(client.Context(), day, "USD"); err == nil || errors.Is(err, country.ErrNoExchangeRate) != missing {
			t.Fatalf("answer %d: %v", i+1, err)
		}
	}
	if quote, err := de.MonthlyQuote(client.Context(), day, "USD"); err != nil || quote.String() != "1.1738" {
		t.Fatal(quote, err)
	}
	fake.AssertSentCount(5)
}

func TestUnexpectedBundesbankAnswersAreNeverUsedAsRates(t *testing.T) {
	row := func(currency, month, value string) string {
		return "BBK:BBEX3(1.0);M;" + currency + ";EUR;BB;AC;A02;" + month + ";" + value + ";0.2;13.4\r\n"
	}
	for name, body := range map[string]string{
		"page instead of data": "<html></html>",
		"renamed column":       "TIME_PERIOD;BBK_STD_CURRENCY;VALUE\r\n2026-01;USD;1.1738\r\n",
		"empty body":           "",
		"other currency":       averageColumns + row("GBP", "2026-01", "1.1738"),
		"other month":          averageColumns + row("USD", "2026-02", "1.1738"),
		"two rows":             averageColumns + januaryUSD + januaryUSD,
		"zero":                 averageColumns + row("USD", "2026-01", "0"),
		"negative":             averageColumns + row("USD", "2026-01", "-1.1738"),
		"decimal comma":        averageColumns + row("USD", "2026-01", "1,1738"),
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := ratesOn(t, 2026, time.February, 1, httpclienttest.Text(body))
			quote, err := de.MonthlyQuote(client.Context(), date.Date{Year: 2026, Month: time.January, Day: 1}, "USD")
			if err == nil || errors.Is(err, country.ErrNoExchangeRate) || !quote.IsZero() {
				t.Fatal(quote, err)
			}
		})
	}
}
