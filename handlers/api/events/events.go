package events

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.EventListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.EventPageOf(r, models.CurrentAccountID(r), q.Filter(), r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString())
}
