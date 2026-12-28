package de

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/invopop/gobl/num"
	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"

	"app/models"
	"app/support/tax/country"
)

const (
	averagesURL      = "https://api.statistiken.bundesbank.de/rest/data/BBEX3/M.%s.EUR.BB.AC.A02"
	averagesLifetime = 365 * 24 * time.Hour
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
	month := first.Format("2006-01")
	quote, err := cache.Remember(ctx, "bundesbank-average:"+foreign+":"+month, averagesLifetime, func(ctx context.Context) (string, error) {
		return fetchAverage(ctx, foreign, month)
	})
	if err != nil {
		return num.Amount{}, err
	}
	return num.AmountFromString(quote)
}

func fetchAverage(ctx context.Context, currency, month string) (string, error) {
	res, err := httpclient.Timeout(3*time.Second).
		QueryParam("startPeriod", month).
		QueryParam("endPeriod", month).
		QueryParam("detail", "dataonly").
		QueryParam("format", "sdmx_csv").
		Get(ctx, fmt.Sprintf(averagesURL, url.PathEscape(currency)))
	if err != nil {
		return "", fmt.Errorf("bundesbank: %w", err)
	}
	if res.Status == http.StatusNotFound {
		return "", country.ErrNoExchangeRate
	}
	if !res.Successful() {
		return "", fmt.Errorf("bundesbank: status %d", res.Status)
	}
	return readAverage(res.Body, currency, month)
}

func readAverage(body []byte, currency, month string) (string, error) {
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil {
		return "", fmt.Errorf("bundesbank: %w", err)
	}
	if len(rows) == 0 || len(rows) > 2 {
		return "", fmt.Errorf("bundesbank: %d rows for one month", len(rows))
	}
	column := map[string]int{}
	for i, name := range rows[0] {
		column[name] = i
	}
	code, hasCode := column["BBK_STD_CURRENCY"]
	period, hasPeriod := column["TIME_PERIOD"]
	value, hasValue := column["OBS_VALUE"]
	if !hasCode || !hasPeriod || !hasValue {
		return "", errors.New("bundesbank: unknown columns")
	}
	if len(rows) == 1 || rows[1][value] == "" {
		return "", country.ErrNoExchangeRate
	}
	row := rows[1]
	quote, err := num.AmountFromString(row[value])
	if err != nil || !quote.IsPositive() || row[code] != currency || row[period] != month {
		return "", fmt.Errorf("bundesbank: unexpected row %q", row)
	}
	return row[value], nil
}
