package trashedinvoices

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
	"app/support/toast"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	page, err := actions.TrashedInvoicesOf(r, models.CurrentAccountID(r), r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("TrashedInvoices/Index", inertia.Props{
		"invoices": page.WithQueryString().OnEachSide(4),
	})
}

func Update(r *web.Request) *web.Response {
	return changes.Redirect[models.Invoice](r, "invoice", actions.RestoreInvoice, "INVOICE_RESTORED", "invoices.show")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := changes.Apply[models.Invoice](r, "invoice", actions.DeleteInvoice); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVOICE_DELETED")
	return web.RedirectRoute("trashed-invoices.index")
}
