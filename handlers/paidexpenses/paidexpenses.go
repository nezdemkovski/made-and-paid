package paidexpenses

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

type PaidExpenseForm struct {
	PaidOn *date.Date `json:"paid_on,omitempty"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PaidExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}
	paidOn := models.Today(r)
	if form.PaidOn != nil {
		paidOn = *form.PaidOn
	}
	return changes.Redirect[models.Expense](r, "expense", func(ctx context.Context, accountID, id int64) error {
		return actions.PayExpense(ctx, accountID, id, paidOn)
	}, "EXPENSE_PAID", "expenses.show")
}

func Destroy(r *web.Request) *web.Response {
	return changes.Redirect[models.Expense](r, "expense", actions.UnpayExpense, "EXPENSE_UNPAID", "expenses.show")
}
