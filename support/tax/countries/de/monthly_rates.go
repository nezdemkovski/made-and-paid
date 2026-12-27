package de

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
)

//go:embed bmf.json
var monthlyData []byte

type publication struct {
	PublishedOn date.Date         `json:"published_on"`
	Source      string            `json:"source"`
	Quotes      map[string]string `json:"quotes"`
}

var monthlyQuotes = mustLoadMonthlyQuotes(monthlyData)

func mustLoadMonthlyQuotes(raw []byte) map[string]publication {
	var data map[string]publication
	if err := json.Unmarshal(raw, &data); err != nil {
		panic(err)
	}
	return data
}

func (Germany) ExchangeRateSource() string { return "BMF" }

func (Germany) MonthlyRate(day, today date.Date, local, foreign string) (num.Amount, bool) {
	if local != "EUR" {
		return num.Amount{}, false
	}
	quote, ok := MonthlyQuote(day, today, foreign)
	if !ok {
		return num.Amount{}, false
	}
	return num.MakeAmount(1, 0).Rescale(16).Divide(quote), true
}

func MonthlyQuote(day, today date.Date, foreign string) (num.Amount, bool) {
	p := monthlyQuotes[fmt.Sprintf("%04d-%02d", day.Year, day.Month)]
	nextMonth := date.Date{Year: day.Year, Month: day.Month, Day: 1}.AddMonths(1)
	if p.PublishedOn.IsZero() || p.PublishedOn.Before(nextMonth) || p.PublishedOn.After(today) {
		return num.Amount{}, false
	}
	return p.quote(foreign)
}

func (p publication) quote(foreign string) (num.Amount, bool) {
	raw, ok := p.Quotes[foreign]
	if !ok {
		return num.Amount{}, false
	}
	quote, err := num.AmountFromString(raw)
	if err != nil || !quote.IsPositive() {
		return num.Amount{}, false
	}
	return quote, true
}
