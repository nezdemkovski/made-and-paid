package uncollectibleinvoices

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Redirect[models.Invoice](r, "invoice", actions.MarkInvoiceUncollectible, "INVOICE_UNCOLLECTIBLE", "invoices.show")
}

func Destroy(r *web.Request) *web.Response {
	return changes.Redirect[models.Invoice](r, "invoice", actions.MarkInvoiceCollectible, "INVOICE_COLLECTIBLE", "invoices.show")
}
