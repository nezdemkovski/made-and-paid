package actions

import (
	"context"

	"app/models"
	"app/support/tax/countries/de/vatreport"
)

type AnnualProgress struct {
	vatreport.Turnover
	Year       int  `json:"year"`
	StartKnown bool `json:"start_known"`
}

func AnnualTurnover(ctx context.Context, accountID int64, year int) (*AnnualProgress, error) {
	member, ok := models.CurrentMembership(ctx)
	if !ok || member.AccountID != accountID || !member.CanView(models.SectionReports) || !member.CanView(models.SectionInvoices) || !CurrentCapabilities(ctx).AccountingReports || year < 2025 || year > vatreport.Year || year > models.Today(ctx).Year {
		return nil, nil
	}
	company, err := CompanyOf(ctx, accountID)
	if err != nil || company.VatPayer() {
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
