package models

import (
	"github.com/invopop/gobl/l10n"

	"app/support/tax/regimes"
)

var CompanyCountries = func() []string {
	defs := l10n.Countries().ISO()
	codes := make([]string, 0, len(defs))
	for _, d := range defs {
		codes = append(codes, string(d.Code))
	}
	return codes
}()

type CountryDefaults struct {
	LocalCurrency   string `json:"local_currency"`
	TimeZone        string `json:"time_zone"`
	ConfirmCurrency bool   `json:"confirm_currency,omitempty"`
}

var CompanyDefaults = func() map[string]CountryDefaults {
	defaults := make(map[string]CountryDefaults, len(CompanyCountries))
	for _, code := range CompanyCountries {
		currency, known := regimes.DefaultCurrency(code)
		zone := "UTC"
		if regime, err := regimes.Find(code); err == nil {
			zone = regime.Location().String()
		}
		defaults[code] = CountryDefaults{LocalCurrency: currency, TimeZone: zone, ConfirmCurrency: !known}
	}
	return defaults
}()
