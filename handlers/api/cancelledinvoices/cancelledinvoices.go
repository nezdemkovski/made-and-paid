package cancelledinvoices

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[actions.InvoiceCancellation]()
	if err != nil {
		return web.Fail(err)
	}
	return changes.Respond[models.Invoice](r, "invoice", form.Cancel, actions.InvoiceDetailOf)
}

func Destroy(r *web.Request) *web.Response {
	return changes.Respond[models.Invoice](r, "invoice", actions.UncancelInvoice, actions.InvoiceDetailOf)
}
