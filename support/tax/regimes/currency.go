package regimes

import (
	"golang.org/x/text/currency"
	"golang.org/x/text/language"
)

func Currency(country string) string {
	code, _ := DefaultCurrency(country)
	return code
}

func DefaultCurrency(country string) (string, bool) {
	if r, err := Find(country); err == nil {
		return r.Currency, true
	}
	switch country {
	case "MR":
		return "MRU", true
	case "VE":
		return "VES", true
	case "SL":
		return "SLE", true
	}
	if region, err := language.ParseRegion(country); err == nil {
		if unit, ok := currency.FromRegion(region); ok {
			return unit.String(), true
		}
	}
	return "EUR", false
}
