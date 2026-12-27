package apiresponse

import (
	"context"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show[M, D any](r *web.Request, param string, detail func(context.Context, M) (D, error)) *web.Response {
	record, err := actions.FromRoute[M](r, param)
	if err != nil {
		return web.Fail(err)
	}
	view, err := detail(r, record)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(view)
}

func Detail[T any](r *web.Request, id int64, respond func(any) *web.Response, load func(context.Context, int64, int64) (T, error)) *web.Response {
	record, err := load(r, models.CurrentAccountID(r), id)
	if err != nil {
		return web.Fail(err)
	}
	return respond(record)
}
