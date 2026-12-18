package expensepayments

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExpensePaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	paymentID, err := actions.RecordExpensePayment(r, accountID, expense.ID, form)
	if err != nil {
		return web.Fail(err)
	}
	payment, err := actions.ExpensePaymentOf(r, accountID, expense.ID, paymentID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(payment).WithStatus(http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	payment, err := actions.ChildFromRoute[models.ExpensePayment](r, "expense_id", expense.ID, "payment")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RemoveExpensePayment(r, models.CurrentAccountID(r), expense.ID, payment.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
