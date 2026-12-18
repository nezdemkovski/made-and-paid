package lockedinvoices

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Redirect[models.Invoice](r, "invoice", actions.LockInvoice, "INVOICE_LOCKED", "invoices.show")
}

func Destroy(r *web.Request) *web.Response {
	return changes.Redirect[models.Invoice](r, "invoice", actions.UnlockInvoice, "INVOICE_UNLOCKED", "invoices.show")
}
