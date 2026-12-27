package invoiceduplicates

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiresponse"
	"app/models"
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
	return apiresponse.Detail(r, id, web.Created, actions.InvoiceDetailOf)
}
