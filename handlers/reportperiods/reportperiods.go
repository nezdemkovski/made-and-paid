package reportperiods

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type PeriodQuery struct {
	actions.ReportFilters
	No int `json:"no,omitempty"`
}

func (q *PeriodQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Year, rule.When(q.Year != 0, rule.Between(models.MinYear, models.MaxYear))),
		rule.Field(&q.Period, rule.In(models.ReportPeriods...)),
		rule.Field(&q.Basis, rule.In(models.ReportBases...)),
		rule.Field(&q.Vat, rule.In(models.ReportVats...)),
		rule.Field(&q.No, rule.When(q.No != 0, rule.Between(1, 12))),
	)
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[PeriodQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	filters, err := q.Resolved(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	no := q.No
	if no == 0 {
		no = actions.CurrentPeriodNo(r, filters.Period)
	}
	period, err := actions.PeriodReportOf(r, accountID, filters.Year, filters.Period, no, filters.Options())
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Reports/Period", inertia.Props{
		"period": inertia.Live(period, events.AccountChanged{AccountID: models.CurrentAccountID(r)}), "filters": filters, "years": actions.ReportYearsOf(r),
		"periods": models.ReportPeriods, "bases": models.ReportBases, "vats": models.ReportVats,
	})
}
