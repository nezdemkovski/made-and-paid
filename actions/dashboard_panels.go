package actions

import (
	"context"
	"slices"

	"app/models"
	"app/support/documents"
)

func dashboardPanelsForCountry(ctx context.Context) []models.DashboardPanel {
	panels := slices.Clone(models.SharedDashboardPanels)
	code := currentCountry(ctx)
	caps := CapabilitiesFor(code)
	if caps.IncomeTax && documents.Registry().IncomeTaxCovers(code, models.Today(ctx).Year) {
		panels = append(panels, models.PanelTaxOverview)
	}
	if caps.VATThreshold {
		panels = append(panels, models.PanelVATTurnover)
	}
	return panels
}

func DashboardPanelsOf(ctx context.Context) []models.DashboardPanel {
	return models.VisiblePanels(ctx, dashboardPanelsForCountry(ctx))
}

func DashboardTurnoverOf(ctx context.Context, accountID int64) (Turnover, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return Turnover{}, err
	}
	return turnoverOf(ctx, accountID, company, turnoverQuery(accountID, models.Today(ctx).Year))
}
