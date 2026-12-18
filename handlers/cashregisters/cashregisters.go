package cashregisters

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.CashRegisterForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreCashRegister(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "CASH_REGISTER_CREATED")
	return web.RedirectRoute("ledger-accounts.show", "bank_account", id)
}

func Destroy(r *web.Request) *web.Response {
	ledger, err := actions.FromRoute[models.BankAccount](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteCashRegister(r, models.CurrentAccountID(r), ledger.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "CASH_REGISTER_DELETED")
	return web.RedirectRoute("bank-overview.show")
}
