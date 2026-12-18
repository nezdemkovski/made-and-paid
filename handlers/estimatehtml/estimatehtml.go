package estimatehtml

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	e, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	html, err := actions.EstimateHTML(r, e)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(string(html))
}
