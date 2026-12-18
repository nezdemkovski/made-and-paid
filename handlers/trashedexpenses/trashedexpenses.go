package trashedexpenses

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
	page, err := actions.TrashedExpensesOf(r, models.CurrentAccountID(r), r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("TrashedExpenses/Index", inertia.Props{
		"expenses": page.WithQueryString().OnEachSide(4),
	})
}

func Update(r *web.Request) *web.Response {
	return changes.Redirect[models.Expense](r, "expense", actions.RestoreExpense, "EXPENSE_RESTORED", "expenses.show")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := changes.Apply[models.Expense](r, "expense", actions.DeleteExpense); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EXPENSE_DELETED")
	return web.RedirectRoute("trashed-expenses.index")
}
