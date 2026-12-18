package tagreports

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type TagReportQuery struct {
	actions.ReportFilters
	Tag string `json:"tag,omitempty"`
}

func (q *TagReportQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Year, rule.When(q.Year != 0, rule.Between(models.MinYear, models.MaxYear))),
		rule.Field(&q.Period, rule.In(models.ReportPeriods...)),
		rule.Field(&q.Basis, rule.In(models.ReportBases...)),
		rule.Field(&q.Vat, rule.In(models.ReportVats...)),
	)
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[TagReportQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	filters, err := q.Resolved(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	report, err := actions.TagReportOf(r, accountID, filters.Year, filters.Period, q.Tag, filters.Options())
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Reports/Tags", inertia.Props{
		"report": inertia.Live(report, events.AccountChanged{AccountID: models.CurrentAccountID(r)}), "filters": TagReportQuery{ReportFilters: filters, Tag: q.Tag},
		"periods": models.ReportPeriods, "bases": models.ReportBases, "vats": models.ReportVats,
		"tags": inertia.Lazy(func(ctx context.Context) ([]models.TagRef, error) { return actions.TagsOf(ctx, accountID) }).Live(events.AccountChanged{AccountID: accountID}),
	})
}
