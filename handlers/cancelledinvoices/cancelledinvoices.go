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
	return changes.Redirect[models.Invoice](r, "invoice", form.Cancel, "INVOICE_CANCELLED", "invoices.show")
}

func Destroy(r *web.Request) *web.Response {
	return changes.Redirect[models.Invoice](r, "invoice", actions.UncancelInvoice, "INVOICE_CANCELLATION_UNDONE", "invoices.show")
}
