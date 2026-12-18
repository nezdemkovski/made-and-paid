package resolvedtodos

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ResolvedTodosForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ResolveTodos(r, models.CurrentAccountID(r), form.Category); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
