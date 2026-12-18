package invoicehtml

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	i, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	html, err := actions.InvoiceHTML(r, i)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(string(html))
}
