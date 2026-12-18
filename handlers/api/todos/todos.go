package todos

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.TodoQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.TodoPageOf(r, models.CurrentAccountID(r), q, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString())
}
