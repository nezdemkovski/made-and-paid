package actions

import (
	"context"
	"slices"

	"app/models"
	"app/support/documents"
	"app/support/tax/country"
)

type CountryCapabilities country.Capabilities

func (c CountryCapabilities) HasDocumentRates() bool {
	return c.DailyExchangeRates || c.MonthlyExchangeRates
}

func (c CountryCapabilities) SupportsFormat(format country.FormatKey) bool {
	return slices.Contains(c.InvoiceFormats, format)
}

func (c CountryCapabilities) SupportsReport(report country.AccountingReport) bool {
	return slices.Contains(c.AccountingReports, report)
}

func CapabilitiesFor(code string) CountryCapabilities {
	return CountryCapabilities(documents.Registry().Profile(code).Capabilities)
}

func defaultsFor(code string) country.Defaults {
	return documents.Registry().Profile(code).Defaults
}

func CompanyVatModes(code string) []models.VatMode {
	if documents.Registry().Profile(code).IdentifiedPerson {
		return []models.VatMode{models.VatModeNonPayer, models.VatModeIdentifiedPerson, models.VatModeVatPayer}
	}
	return models.DefaultVatModes
}

func SmallBusinessCountries() []string {
	countries := []string{}
	for _, code := range documents.Registry().Codes() {
		if CapabilitiesFor(code).SmallBusinessExemption {
			countries = append(countries, code)
		}
	}
	return countries
}

func CountryVatModes() map[string][]models.VatMode {
	modes := make(map[string][]models.VatMode)
	for _, code := range documents.Registry().Codes() {
		modes[code] = CompanyVatModes(code)
	}
	return modes
}

type accountCountryKey struct{}

func WithAccountCountry(ctx context.Context, country string) context.Context {
	return context.WithValue(ctx, accountCountryKey{}, country)
}

func currentCountry(ctx context.Context) string {
	code, _ := ctx.Value(accountCountryKey{}).(string)
	return code
}

func CurrentCapabilities(ctx context.Context) CountryCapabilities {
	return CapabilitiesFor(currentCountry(ctx))
}

func DomesticBankAccountOf(ctx context.Context, number string) *country.BankAccount {
	a, ok := documents.Registry().DomesticBankAccount(currentCountry(ctx), number, models.Today(ctx))
	if !ok {
		return nil
	}
	return &a
}
