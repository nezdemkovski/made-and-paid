package sentinvoices

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Respond[models.Invoice](r, "invoice", actions.MarkInvoiceSent, actions.InvoiceDetailOf)
}
