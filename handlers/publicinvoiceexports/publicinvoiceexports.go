package publicinvoiceexports

import (
	"bytes"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	i, err := actions.InvoiceByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	data, name, err := actions.InvoiceExport(r, i, models.DocumentFormat(r.PathValue("format")))
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(name, bytes.NewReader(data)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}
