package invoiceattachments

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := actions.AttachmentFromRoute(r, actions.InvoiceFiles(invoice.ID))
	if err != nil {
		return web.Fail(err)
	}
	return actions.FileResponse(r, f)
}
