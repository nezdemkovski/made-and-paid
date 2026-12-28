package de_test

import (
	"errors"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclienttest"

	"app/support/tax/countries/de"
	"app/support/tax/country"
)

const dailyColumns = "\ufeffDATAFLOW;BBK_STD_FREQ;BBK_STD_CURRENCY;BBK_ERX_PARTNER_CURRENCY;BBK_ERX_SERIES_TYPE;BBK_ERX_RATE_TYPE;BBK_ERX_SUFFIX;TIME_PERIOD;OBS_VALUE;OBS_STATUS\r\n"

func dailyRow(day, value string) string {
	return dailyColumns + "BBK:BBEX3(1.0);D;USD;EUR;BB;AC;000;" + day + ";" + value + ";\r\n"
}

func TestPaymentRateUsesTheLastTargetDayAndRequestsItOnce(t *testing.T) {
	client, fake := ratesOn(t, 2026, time.December, 28)
	fake.Respond("https://api.statistiken.bundesbank.de/rest/data/BBEX3/D.USD.EUR.BB.AC.000*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		u, _ := url.Parse(r.URL)
		return httpclienttest.Text(dailyRow(u.Query().Get("startPeriod"), "1.0695"))
	}))
	for _, tc := range []struct{ paid, published string }{
		{"2026-01-01", "2025-12-31"},
		{"2026-04-03", "2026-04-02"}, {"2026-04-06", "2026-04-02"}, {"2026-04-07", "2026-04-07"},
		{"2026-05-01", "2026-04-30"},
		{"2026-10-03", "2026-10-02"}, {"2025-10-03", "2025-10-03"},
		{"2026-12-24", "2026-12-24"}, {"2026-12-25", "2026-12-24"}, {"2026-12-27", "2026-12-24"},
	} {
		paid, _ := date.Parse(tc.paid)
		rate, err := de.Germany{}.PaymentRateOn(client.Context(), "USD", paid)
		if err != nil || rate.Provider != "ECB" || rate.PublishedOn.String() != tc.published || rate.UnitsPerEuro.String() != "1.0695" {
			t.Errorf("%s: %+v, %v", tc.paid, rate, err)
		}
	}
	fake.AssertSentCount(7)
}

func TestPaymentRateIsRequestedAgainUntilTheDayIsPublished(t *testing.T) {
	client, fake := ratesOn(t, 2026, time.December, 28,
		httpclienttest.Text(dailyColumns), httpclienttest.Text(dailyRow("2026-12-28", ".")),
		httpclienttest.FailedConnection(), httpclienttest.Text(dailyRow("2026-12-28", "1.0702")))
	today := date.Date{Year: 2026, Month: time.December, Day: 28}
	for i, missing := range []bool{true, true, false} {
		if _, err := (de.Germany{}).PaymentRateOn(client.Context(), "USD", today); err == nil || errors.Is(err, country.ErrNoExchangeRate) != missing {
			t.Fatalf("answer %d: %v", i+1, err)
		}
	}
	for range 2 {
		if rate, err := (de.Germany{}).PaymentRateOn(client.Context(), "USD", today); err != nil || rate.UnitsPerEuro.String() != "1.0702" {
			t.Fatal(rate, err)
		}
	}
	if _, err := (de.Germany{}).PaymentRateOn(client.Context(), "USD", today.AddDays(1)); !errors.Is(err, country.ErrNoExchangeRate) {
		t.Error(err)
	}
	fake.AssertSentCount(4)
}
