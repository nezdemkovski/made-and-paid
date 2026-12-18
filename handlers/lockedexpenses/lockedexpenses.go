package lockedexpenses

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Redirect[models.Expense](r, "expense", actions.LockExpense, "EXPENSE_LOCKED", "expenses.show")
}

func Destroy(r *web.Request) *web.Response {
	return changes.Redirect[models.Expense](r, "expense", actions.UnlockExpense, "EXPENSE_UNLOCKED", "expenses.show")
}
