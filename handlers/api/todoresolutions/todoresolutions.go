package todoresolutions

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	todo, err := actions.FromRoute[models.Todo](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ResolveTodo(r, accountID, todo.ID); err != nil {
		return web.Fail(err)
	}
	view, err := actions.TodoOf(r, accountID, todo.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(view)
}

func Destroy(r *web.Request) *web.Response {
	todo, err := actions.FromRoute[models.Todo](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReopenTodo(r, models.CurrentAccountID(r), todo.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
