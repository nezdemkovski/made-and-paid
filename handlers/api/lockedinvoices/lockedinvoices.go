package lockedinvoices

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Respond[models.Invoice](r, "invoice", actions.LockInvoice, actions.InvoiceDetailOf)
}

func Destroy(r *web.Request) *web.Response {
	return changes.Respond[models.Invoice](r, "invoice", actions.UnlockInvoice, actions.InvoiceDetailOf)
}
