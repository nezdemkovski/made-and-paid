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

	"app/support/tax/country"
)

type bundesbankSeries struct {
	url          string
	periodLayout string
}

var (
	monthlyAverages = bundesbankSeries{"https://api.statistiken.bundesbank.de/rest/data/BBEX3/M.%s.EUR.BB.AC.A02", "2006-01"}
	dailyReferences = bundesbankSeries{"https://api.statistiken.bundesbank.de/rest/data/BBEX3/D.%s.EUR.BB.AC.000", "2006-01-02"}
)

const publishedQuoteLifetime = 365 * 24 * time.Hour

func (s bundesbankSeries) quoteOn(ctx context.Context, currency string, day date.Date) (num.Amount, error) {
	period := day.Format(s.periodLayout)
	quote, err := cache.Remember(ctx, "bundesbank:"+currency+":"+period, publishedQuoteLifetime, func(ctx context.Context) (string, error) {
		return s.fetch(ctx, currency, period)
	})
	if err != nil {
		return num.Amount{}, err
	}
	return num.AmountFromString(quote)
}

func (s bundesbankSeries) fetch(ctx context.Context, currency, period string) (string, error) {
	res, err := httpclient.Timeout(3*time.Second).
		QueryParam("startPeriod", period).
		QueryParam("endPeriod", period).
		QueryParam("detail", "dataonly").
		QueryParam("format", "sdmx_csv").
		Get(ctx, fmt.Sprintf(s.url, url.PathEscape(currency)))
	if err != nil {
		return "", fmt.Errorf("bundesbank: %w", err)
	}
	if res.Status == http.StatusNotFound {
		return "", country.ErrNoExchangeRate
	}
	if !res.Successful() {
		return "", fmt.Errorf("bundesbank: status %d", res.Status)
	}
	return readQuote(res.Body, currency, period)
}

func readQuote(body []byte, currency, period string) (string, error) {
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil {
		return "", fmt.Errorf("bundesbank: %w", err)
	}
	if len(rows) == 0 || len(rows) > 2 {
		return "", fmt.Errorf("bundesbank: %d rows for one period", len(rows))
	}
	column := map[string]int{}
	for i, name := range rows[0] {
		column[name] = i
	}
	code, hasCode := column["BBK_STD_CURRENCY"]
	listed, hasPeriod := column["TIME_PERIOD"]
	value, hasValue := column["OBS_VALUE"]
	if !hasCode || !hasPeriod || !hasValue {
		return "", errors.New("bundesbank: unknown columns")
	}
	if len(rows) == 1 || rows[1][value] == "" || rows[1][value] == "." {
		return "", country.ErrNoExchangeRate
	}
	row := rows[1]
	quote, err := num.AmountFromString(row[value])
	if err != nil || !quote.IsPositive() || row[code] != currency || row[listed] != period {
		return "", fmt.Errorf("bundesbank: unexpected row %q", row)
	}
	return row[value], nil
}
