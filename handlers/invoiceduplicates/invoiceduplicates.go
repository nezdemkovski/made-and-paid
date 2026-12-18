package invoiceduplicates

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.DuplicateInvoice(r, models.CurrentAccountID(r), invoice.ID)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVOICE_DUPLICATED")
	return web.RedirectRoute("invoices.show", "invoice", id)
}
