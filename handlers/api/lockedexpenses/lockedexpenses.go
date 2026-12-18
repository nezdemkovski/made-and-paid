package lockedexpenses

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Respond[models.Expense](r, "expense", actions.LockExpense, actions.ExpenseDetailOf)
}

func Destroy(r *web.Request) *web.Response {
	return changes.Respond[models.Expense](r, "expense", actions.UnlockExpense, actions.ExpenseDetailOf)
}
