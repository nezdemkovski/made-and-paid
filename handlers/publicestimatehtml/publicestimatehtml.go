package publicestimatehtml

import (
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	e, err := actions.EstimateByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	html, err := actions.EstimateHTML(r, e)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(string(html))
}
