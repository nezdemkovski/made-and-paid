package changes

import (
	"context"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiresponse"
	"app/models"
	"app/support/toast"
)

type Change func(ctx context.Context, accountID, id int64) error

func Apply[T any](r *web.Request, param string, change Change) (int64, error) {
	record, err := actions.FromRoute[T](r, param)
	if err != nil {
		return 0, err
	}
	key, err := model.RouteKey(&record, "")
	if err != nil {
		return 0, err
	}
	id := key.(int64)
	return id, change(r, models.CurrentAccountID(r), id)
}

func Redirect[T any](r *web.Request, param string, change Change, code, show string) *web.Response {
	id, err := Apply[T](r, param, change)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, code)
	return web.RedirectRoute(show, param, id)
}

func Respond[T, R any](r *web.Request, param string, change Change, load func(context.Context, int64, int64) (R, error)) *web.Response {
	id, err := Apply[T](r, param, change)
	if err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, id, http.StatusOK, load)
}
