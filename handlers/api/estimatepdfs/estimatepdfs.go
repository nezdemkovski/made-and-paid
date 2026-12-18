package estimatepdfs

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	estimate, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	pdf, name, err := actions.EstimatePDF(r, estimate)
	if err != nil {
		return web.Fail(err)
	}
	return actions.PdfResponse(name, pdf, true)
}
