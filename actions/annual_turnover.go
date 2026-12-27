package actions

import (
	"context"

	"app/models"
	"app/support/documents"
	"app/support/tax/countries/de/vatreport"
	"app/support/tax/country"
)

type AnnualProgress struct {
	vatreport.Turnover
	Year       int  `json:"year"`
	StartKnown bool `json:"start_known"`
}

func SupportsAnnualTurnover(ctx context.Context) bool {
	provider, ok := country.Capability[country.AnnualTurnover](documents.Registry(), currentCountry(ctx))
	return ok && provider.AnnualTurnoverRule() == country.GermanSmallBusiness
}

func AnnualTurnover(ctx context.Context, accountID int64, year int) (*AnnualProgress, error) {
	member, ok := models.CurrentMembership(ctx)
	if !ok || member.AccountID != accountID || !member.CanView(models.SectionReports) || !member.CanView(models.SectionInvoices) {
		return nil, nil
	}
	if !SupportsAnnualTurnover(ctx) || year < 2025 || year > vatreport.Year || year > models.Today(ctx).Year {
		return nil, nil
	}
	company, err := CompanyOf(ctx, accountID)
	if err != nil || company.Country != currentCountry(ctx) || company.VatPayer() {
		return nil, err
	}
	settings, err := reportPreferences(ctx, accountID)
	if err != nil {
		return nil, err
	}
	start := ValueOr(settings.BusinessStartYear, 0)
	if start > year {
		return nil, nil
	}
	report, err := germanVAT(ctx, accountID, vatreport.Period{Year: year, Month: 1, Months: 12, StartYear: year == start})
	if err != nil {
		return nil, err
	}
	return &AnnualProgress{Turnover: report.Turnover, Year: year, StartKnown: start != 0}, nil
}
