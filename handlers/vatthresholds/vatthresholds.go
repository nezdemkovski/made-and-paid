package vatthresholds

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type ThresholdQuery struct {
	Year int                     `json:"year,omitempty"`
	List models.VatThresholdList `json:"list,omitempty"`
}

func (q *ThresholdQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Year, rule.When(q.Year != 0, rule.Between(models.MinYear, models.MaxYear))),
		rule.Field(&q.List, rule.In(models.VatThresholdLists...)),
	)
}

func Update(r *web.Request) *web.Response {
	f, err := r.Validate[actions.TurnoverAdjustmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveTurnoverAdjustment(r, models.CurrentAccountID(r), f); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[ThresholdQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if q.Year == 0 {
		q.Year = models.Today(r).Year
	}
	if q.List == "" {
		q.List = models.ThresholdCurrentPeriod
	}
	threshold, err := actions.VatThresholdInvoicesOf(r, models.CurrentAccountID(r), q.Year, q.List, r.Page(40))
	if err != nil {
		return web.Fail(err)
	}
	threshold.Invoices = threshold.Invoices.WithQueryString()
	return inertia.Render("Reports/VatThreshold", inertia.Props{"threshold": inertia.Live(threshold, events.AccountChanged{AccountID: models.CurrentAccountID(r)})})
}
