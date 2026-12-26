package ecb

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"

	"app/support/tax/calendar"
	"app/support/tax/country"
)

const (
	recent  = "https://www.ecb.europa.eu/stats/eurofxref/eurofxref-hist-90d.xml"
	history = "https://www.ecb.europa.eu/stats/eurofxref/eurofxref-hist.xml"
)

func RateOn(ctx context.Context, currency string, day, today date.Date) (country.PaymentRate, error) {
	if day.After(today) || day.Year < 2002 {
		return country.PaymentRate{}, country.ErrNoExchangeRate
	}
	for closed(day) {
		day = day.AddDays(-1)
	}
	endpoint := recent
	if day.DaysUntil(today) > 80 {
		endpoint = history
	}
	res, err := httpclient.Timeout(6*time.Second).Get(ctx, endpoint)
	if err != nil {
		return country.PaymentRate{}, err
	}
	if !res.Successful() {
		return country.PaymentRate{}, fmt.Errorf("ECB status %d", res.Status)
	}
	return read(res.Body, currency, day)
}

func closed(day date.Date) bool {
	if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
		return true
	}
	switch day.Format("01-02") {
	case "01-01", "05-01", "12-25", "12-26":
		return true
	}
	switch date.Of(calendar.EasterSunday(day.Year)).DaysUntil(day) {
	case -2, 1:
		return true
	}
	return false
}

func read(body []byte, currency string, day date.Date) (country.PaymentRate, error) {
	decoder := xml.NewDecoder(bytes.NewReader(body))
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return country.PaymentRate{}, country.ErrNoExchangeRate
		}
		if err != nil {
			return country.PaymentRate{}, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "Cube" || start.Name.Space != "http://www.ecb.int/vocabulary/2002-08-01/eurofxref" {
			continue
		}
		for _, a := range start.Attr {
			if a.Name.Local != "time" {
				continue
			}
			if a.Value != day.String() {
				if err := decoder.Skip(); err != nil {
					return country.PaymentRate{}, err
				}
				continue
			}
			var table struct {
				Rates []struct {
					Currency string `xml:"currency,attr"`
					Rate     string `xml:"rate,attr"`
				} `xml:"Cube"`
			}
			if err := decoder.DecodeElement(&table, &start); err != nil {
				return country.PaymentRate{}, err
			}
			var quote country.PaymentRate
			for _, item := range table.Rates {
				if item.Currency != currency {
					continue
				}
				units, err := num.AmountFromString(item.Rate)
				if err != nil || !units.IsPositive() || quote.Provider != "" {
					return country.PaymentRate{}, errors.New("invalid ECB quote")
				}
				quote = country.PaymentRate{Provider: "ECB", PublishedOn: day, UnitsPerEuro: units}
			}
			if quote.Provider == "" {
				return country.PaymentRate{}, country.ErrNoExchangeRate
			}
			return quote, nil
		}
	}
}
