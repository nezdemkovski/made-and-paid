package recurringexpenses

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Destroy(r *web.Request) *web.Response {
	if err := actions.DeleteExpenseGenerators(r, models.CurrentAccountID(r)); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "RECURRING_EXPENSES_DELETED")
	return web.RedirectRoute("expense-generators.index")
}
