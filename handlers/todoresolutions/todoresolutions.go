package todoresolutions

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	todo, err := actions.FromRoute[models.Todo](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ResolveTodo(r, models.CurrentAccountID(r), todo.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "TODO_RESOLVED")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	todo, err := actions.FromRoute[models.Todo](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReopenTodo(r, models.CurrentAccountID(r), todo.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "TODO_REOPENED")
	return web.Back()
}
