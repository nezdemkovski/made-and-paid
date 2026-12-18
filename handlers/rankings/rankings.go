package rankings

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

const allRows = 0

type RankingsQuery struct {
	Year      int  `json:"year,omitempty"`
	Customers bool `json:"customers,omitempty"`
	Debtors   bool `json:"debtors,omitempty"`
	Suppliers bool `json:"suppliers,omitempty"`
	Creditors bool `json:"creditors,omitempty"`
}

func (q *RankingsQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Year, rule.When(q.Year != 0, rule.Between(models.MinYear, models.MaxYear))))
}

type RankingQuery struct {
	Year int  `json:"year,omitempty"`
	Only bool `json:"only,omitempty"`
}

func (q *RankingQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Year, rule.When(q.Year != 0, rule.Between(models.MinYear, models.MaxYear))))
}

func yearOr(r *web.Request, year int) int {
	if year == 0 {
		return models.Today(r).Year
	}
	return year
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[RankingsQuery]()
	if err != nil {
		return web.Fail(err)
	}
	q.Year = yearOr(r, q.Year)
	only := map[models.RankingKind]bool{
		models.RankingCustomers: q.Customers, models.RankingDebtors: q.Debtors,
		models.RankingSuppliers: q.Suppliers, models.RankingCreditors: q.Creditors,
	}
	accountID := models.CurrentAccountID(r)
	return inertia.Render("Reports/Rankings", inertia.Props{
		"rankings": inertia.Lazy(func(ctx context.Context) (actions.Rankings, error) {
			return actions.RankingsOf(ctx, accountID, q.Year, only)
		}).Live(events.AccountChanged{AccountID: accountID}),
		"filters": q,
	})
}

func Show(r *web.Request) *web.Response {
	kind := models.RankingKind(r.PathValue("kind"))
	if !slices.Contains(models.RankingKinds, kind) {
		return web.Abort(http.StatusNotFound)
	}
	q, err := r.Query[RankingQuery]()
	if err != nil {
		return web.Fail(err)
	}
	q.Year = yearOr(r, q.Year)
	accountID := models.CurrentAccountID(r)
	return inertia.Render("Reports/Ranking", inertia.Props{
		"ranking": inertia.Lazy(func(ctx context.Context) (actions.Ranking, error) {
			rows, err := actions.RankingOf(ctx, accountID, q.Year, kind, q.Only, allRows)
			return actions.Ranking{Year: q.Year, Kind: kind, Only: q.Only, Rows: rows}, err
		}).Live(events.AccountChanged{AccountID: accountID}),
	})
}
