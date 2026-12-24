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
	Source string            `json:"source"`
	Quotes map[string]string `json:"quotes"`
}

var monthlyQuotes = func() map[string]publication {
	var data map[string]publication
	if err := json.Unmarshal(monthlyData, &data); err != nil {
		panic(err)
	}
	return data
}()

func MonthlyRate(day date.Date, foreign string) (num.Amount, bool) {
	quote, ok := MonthlyQuote(day, foreign)
	if !ok {
		return num.Amount{}, false
	}
	return num.MakeAmount(1, 0).Rescale(16).Divide(quote), true
}

func MonthlyQuote(day date.Date, foreign string) (num.Amount, bool) {
	raw, ok := monthlyQuotes[fmt.Sprintf("%04d-%02d", day.Year, day.Month)].Quotes[foreign]
	if !ok {
		return num.Amount{}, false
	}
	quote, err := num.AmountFromString(raw)
	if err != nil || !quote.IsPositive() {
		return num.Amount{}, false
	}
	return quote, true
}
