package progress

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	p, err := actions.BackgroundProgressOf(r)
	if err != nil {
		return web.Fail(err)
	}
	res := web.JSON(p).WithHeader("Cache-Control", "no-store")
	if p.Status != actions.ProgressOK {
		return res.WithStatus(http.StatusServiceUnavailable)
	}
	return res
}
