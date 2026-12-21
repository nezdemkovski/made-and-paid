package cnb

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"

	"app/support/tax/decimal"
)

const dailyURL = "https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/daily.txt"

type Table struct {
	Date date.Date
	Rate *num.Amount
}

var ErrNoTable = errors.New("cnb: no exchange rate table for the day")

func RateOn(ctx context.Context, currency string, day date.Date) (Table, error) {
	res, err := httpclient.Timeout(3*time.Second).QueryParam("date", day.Format("02.01.2006")).Get(ctx, dailyURL)
	if err != nil {
		return Table{}, fmt.Errorf("cnb: %w", err)
	}
	if !res.Successful() {
		return Table{}, fmt.Errorf("cnb: status %d", res.Status)
	}
	table, ok := readRate(string(res.Body), currency, day)
	if !ok {
		return Table{}, ErrNoTable
	}
	return table, nil
}

func readRate(body, currency string, requested date.Date) (Table, bool) {
	lines := strings.Split(body, "\n")
	header, _, ok := strings.Cut(lines[0], "#")
	if !ok {
		return Table{}, false
	}
	header = strings.TrimSpace(header)
	publishedAt, err := time.Parse("02 Jan 2006", header)
	if err != nil {
		publishedAt, err = time.Parse("02.01.2006", header)
	}
	if err != nil {
		return Table{}, false
	}
	published := date.Of(publishedAt)
	if published.After(requested) || published.DaysUntil(requested) > 7 {
		return Table{}, false
	}
	if len(lines) < 3 || strings.TrimSpace(lines[1]) != "Country|Currency|Amount|Code|Rate" {
		return Table{}, false
	}
	table := Table{Date: published}
	hasQuotes := false
	for _, line := range lines[2:] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		columns := strings.Split(strings.TrimSpace(line), "|")
		if len(columns) != 5 || len(columns[3]) != 3 {
			return Table{}, false
		}
		units, unitErr := num.AmountFromString(columns[2])
		quote, quoteErr := num.AmountFromString(strings.ReplaceAll(columns[4], ",", "."))
		if unitErr != nil || quoteErr != nil || units.Compare(decimal.Zero()) <= 0 || quote.Compare(decimal.Zero()) <= 0 {
			return Table{}, false
		}
		hasQuotes = true
		if columns[3] == currency {
			rate := decimal.Div(quote, units).Rescale(decimal.RateScale)
			table.Rate = &rate
		}
	}
	return table, hasQuotes
}
