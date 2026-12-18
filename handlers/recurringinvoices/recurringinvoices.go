package recurringinvoices

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Destroy(r *web.Request) *web.Response {
	if err := actions.DeleteRecurringGenerators(r, models.CurrentAccountID(r)); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "RECURRING_INVOICES_DELETED")
	return web.RedirectRoute("generators.index")
}
