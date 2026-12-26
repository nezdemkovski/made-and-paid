package reportsettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Show(r *web.Request) *web.Response {
	s, err := actions.ReportSettingsOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	settings := map[string]any{"goal_basis": s.GoalBasis}
	if actions.CurrentCapabilities(r).AccountingReports {
		settings["business_start_year"] = s.BusinessStartYear
	}
	if actions.CurrentCapabilities(r).VATThreshold {
		settings["vat_turnover_limit"] = s.VatTurnoverLimit
		settings["vat_turnover_hard_limit"] = s.VatTurnoverHardLimit
	}
	return inertia.Render("Reports/Settings", inertia.Props{"settings": settings, "bases": models.GoalBases})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ReportSettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateReportSettings(r, models.CurrentAccountID(r), form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "REPORT_SETTINGS_SAVED")
	return web.Back()
}
