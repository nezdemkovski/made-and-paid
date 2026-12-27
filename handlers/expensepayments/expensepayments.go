package expensepayments

import (
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExpensePaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !form.PaidOn.Present {
		return web.Invalid("paid_on", lang.Get(r, "validation.payment_date_required"))
	}
	if !form.Amount.Present {
		return web.Invalid("amount", lang.Get(r, "validation.payment_amount_required"))
	}
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.RecordExpensePayment(r, models.CurrentAccountID(r), expense.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.FlashWith(r, "PAYMENT_RECORDED", map[string]any{"amount": form.Amount.Value, "paid_on": form.PaidOn.Value})
	return web.RedirectRoute("expenses.show", &expense)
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
	toast.Flash(r, "PAYMENT_REMOVED")
	return web.RedirectRoute("expenses.show", &expense)
}
