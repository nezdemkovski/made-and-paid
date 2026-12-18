package taxes

import (
	"cmp"
	"context"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type TaxYearQuery struct {
	Year int           `json:"year,omitempty"`
	Tab  models.TaxTab `json:"tab,omitempty"`
}

func (q *TaxYearQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Year, rule.When(q.Year != 0, rule.Between(models.MinYear, models.MaxYear))),
		rule.Field(&q.Tab, rule.In(models.TaxTabs...)),
	)
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[TaxYearQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if q.Year == 0 {
		q.Year = models.Today(r).Year
	}
	accountID := models.CurrentAccountID(r)
	year, err := actions.TaxYearOf(r, accountID, q.Year)
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(year.Years, year.Year) {
		return inertia.Render("Taxes/Index", inertia.Props{
			"taxYear": map[string]any{"year": year.Year, "years": year.Years},
			"tab":     cmp.Or(q.Tab, models.TaxTabAdvances),
		})
	}
	changed := events.AccountChanged{AccountID: accountID}
	return inertia.Render("Taxes/Index", inertia.Props{
		"taxYear": inertia.Live(year, changed),
		"tab":     cmp.Or(q.Tab, models.TaxTabAdvances),
		"estimate": inertia.Defer(func(ctx context.Context) (actions.TaxEstimate, error) {
			return actions.TaxEstimateOf(ctx, accountID, q.Year)
		}).Live(changed),
	})
}
