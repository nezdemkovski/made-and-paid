package generatorinvoices

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.Generator](r)
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.IssueFromGenerator(r, models.CurrentAccountID(r), generator.ID)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVOICE_ISSUED_FROM_TEMPLATE")
	return web.RedirectRoute("invoices.show", "invoice", id)
}
