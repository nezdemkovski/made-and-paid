package publicestimatepdfs

import (
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	q, err := r.Query[actions.PdfQuery]()
	if err != nil {
		return web.Fail(err)
	}
	e, err := actions.EstimateByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	pdf, name, err := actions.EstimatePDF(r, e)
	if err != nil {
		return web.Fail(err)
	}
	return actions.PdfResponse(name, pdf, q.Download)
}
