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
	for offset := 1; offset <= published.DaysUntil(requested); offset++ {
		if fixingDay(publishedAt.AddDate(0, 0, offset)) {
			return Table{}, false
		}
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

func fixingDay(day time.Time) bool {
	if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
		return false
	}
	switch day.Format("01-02") {
	case "01-01", "05-01", "05-08", "07-05", "07-06", "09-28", "10-28", "11-17", "12-24", "12-25", "12-26":
		return false
	}
	easter := easterSunday(day.Year())
	return !day.Equal(easter.AddDate(0, 0, 1)) && (day.Year() < 2016 || !day.Equal(easter.AddDate(0, 0, -2)))
}

func easterSunday(year int) time.Time {
	a, b, c := year%19, year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return time.Date(year, time.Month(n/31), n%31+1, 0, 0, 0, 0, time.UTC)
}
