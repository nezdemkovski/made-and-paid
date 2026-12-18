package cancelledinvoices

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Redirect[models.Invoice](r, "invoice", actions.CancelInvoice, "INVOICE_CANCELLED", "invoices.show")
}

func Destroy(r *web.Request) *web.Response {
	return changes.Redirect[models.Invoice](r, "invoice", actions.UncancelInvoice, "INVOICE_CANCELLATION_UNDONE", "invoices.show")
}
