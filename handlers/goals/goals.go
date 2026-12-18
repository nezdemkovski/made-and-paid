package goals

import (
	"cmp"
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

const (
	defaultIncomePct  = 5
	defaultExpensePct = -5
)

type GoalsQuery struct {
	Year       int                           `json:"year,omitempty"`
	Basis      models.GoalBasis              `json:"basis,omitempty"`
	IncomePct  *int                          `json:"income_pct,omitempty"`
	ExpensePct *int                          `json:"expense_pct,omitempty"`
	Tab        models.GoalTab                `json:"tab,omitempty"`
	Edit       validation.Sometimes[*string] `json:"edit,omitzero"`
}

func (q *GoalsQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Year, rule.When(q.Year != 0, rule.Between(models.MinYear, models.MaxYear))),
		rule.Field(&q.Basis, rule.In(models.GoalBases...)),
		rule.Field(&q.Tab, rule.In(models.GoalTabs...)),
	)
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[GoalsQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if q.Year == 0 {
		q.Year = models.Today(r).Year
	}
	accountID := models.CurrentAccountID(r)
	goals, err := actions.GoalsOf(r, accountID, q.Year)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Reports/Goals", inertia.Props{
		"goals": goals, "bases": models.GoalBases, "tab": cmp.Or(q.Tab, models.GoalTabInvoices),
		"editing": q.Edit.Present,
		"plans": inertia.Optional(func(ctx context.Context) ([]actions.GoalPlan, error) {
			basis := q.Basis
			if basis == "" {
				basis = models.GoalIssued
			}
			return actions.GoalPlansOf(ctx, accountID, q.Year, basis, actions.ValueOr(q.IncomePct, defaultIncomePct), actions.ValueOr(q.ExpensePct, defaultExpensePct))
		}),
	})
}

func Update(r *web.Request) *web.Response {
	year, err := actions.YearFromRoute(r, "year")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.GoalsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveGoals(r, models.CurrentAccountID(r), year, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "GOALS_SAVED")
	return web.RedirectRoute("goals.index", "year", year)
}
