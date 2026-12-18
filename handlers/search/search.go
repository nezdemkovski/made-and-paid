package search

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type QuickQuery struct {
	Q string `json:"q"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[QuickQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID, sections := models.CurrentAccountID(r), models.ViewableSections(r)
	if r.WantsJSON() {
		results, err := actions.QuickSearch(r, accountID, q.Q, sections)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(results)
	}
	return inertia.Render("Search/Index", inertia.Props{
		"q": q.Q,
		"results": func(ctx context.Context) (actions.QuickResults, error) {
			return actions.QuickSearch(ctx, accountID, q.Q, sections)
		},
	})
}
