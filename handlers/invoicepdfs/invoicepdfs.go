package invoicepdfs

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	q, err := r.Query[actions.PdfQuery]()
	if err != nil {
		return web.Fail(err)
	}
	i, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	pdf, name, err := actions.InvoicePDF(r, i)
	if err != nil {
		return web.Fail(err)
	}
	return actions.PdfResponse(name, pdf, q.Download)
}
