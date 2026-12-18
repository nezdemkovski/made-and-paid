package publicinvoicehtml

import (
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	i, err := actions.InvoiceByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	html, err := actions.InvoiceHTML(r, i)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(string(html))
}
