package reports

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.ReportFilters]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	report := laravel.Once(func(ctx context.Context) (actions.YearReport, error) {
		return actions.YearReportOf(ctx, accountID, q)
	})
	return inertia.Render("Reports/Index", inertia.Props{
		"report": inertia.Lazy(report).Live(events.AccountChanged{AccountID: accountID}),
		"filters": func(ctx context.Context) (actions.ReportFilters, error) {
			year, err := report(ctx)
			return year.Filters(), err
		},
		"annualTurnover": inertia.Lazy(func(ctx context.Context) (any, error) {
			if !actions.CurrentCapabilities(ctx).AccountingReports {
				return nil, nil
			}
			year, err := report(ctx)
			if err != nil {
				return nil, err
			}
			return actions.AnnualTurnover(ctx, accountID, year.Year)
		}).Live(events.AccountChanged{AccountID: accountID}),
		"periods": models.ReportPeriods, "bases": models.ReportBases, "vats": models.ReportVats,
	})
}
