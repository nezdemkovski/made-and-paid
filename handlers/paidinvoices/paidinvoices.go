package paidinvoices

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Redirect[models.Invoice](r, "invoice", actions.PayInvoice, "INVOICE_PAID", "invoices.show")
}

func Destroy(r *web.Request) *web.Response {
	return changes.Redirect[models.Invoice](r, "invoice", actions.UnpayInvoice, "INVOICE_UNPAID", "invoices.show")
}
