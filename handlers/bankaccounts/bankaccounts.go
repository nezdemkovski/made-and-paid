package bankaccounts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/bankdetails"
	"app/models"
	"app/support/toast"
)

func Index(r *web.Request) *web.Response {
	q, err := r.Query[bankdetails.Lookup]()
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.BankAccountListOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("BankAccounts/Index", inertia.Props{"bankDetails": q.Details(), "bankAccounts": list, "currencies": actions.CurrencyOptions(r)})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.BankAccountForm]()
	if err != nil {
		return web.Fail(err)
	}

	account, err := actions.CreateBankAccount(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "createdSettingId", account.ID)
	toast.Flash(r, "BANK_ACCOUNT_CREATED")
	return web.RedirectRoute("bank-accounts.index")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.BankAccountForm]()
	if err != nil {
		return web.Fail(err)
	}
	a, err := actions.BankAccountFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ChangeBankAccount(r, a, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "BANK_ACCOUNT_SAVED")
	return web.RedirectRoute("bank-accounts.index")
}

func Destroy(r *web.Request) *web.Response {
	a, err := actions.BankAccountFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteBankAccount(r, a); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "BANK_ACCOUNT_DELETED")
	return web.RedirectRoute("bank-accounts.index")
}
