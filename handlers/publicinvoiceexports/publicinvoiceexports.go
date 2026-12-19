package publicinvoiceexports

import (
	"bytes"

	"go.laravel.com/web"

	"app/actions"
	"app/support/tax/country"
)

func Show(r *web.Request) *web.Response {
	i, err := actions.InvoiceByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	doc, err := actions.InvoiceExport(r, i, country.FormatKey(r.PathValue("format")))
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(doc.Name, bytes.NewReader(doc.Data)).WithHeader("Content-Type", doc.ContentType)
}
