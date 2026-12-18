package ledgeraccounts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Index(r *web.Request) *web.Response {
	list, err := actions.LedgerAccountsOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Bank/Accounts/Index", inertia.Props{"ledgerAccounts": list, "currencies": actions.CurrencyOptions(r)})
}

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[actions.LedgerFilters]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	ledger, err := actions.FromRoute[models.BankAccount](r)
	if err != nil {
		return web.Fail(err)
	}
	account, err := actions.LedgerAccountOf(r, ledger)
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.LedgerMovements(r, accountID, ledger.ID, filters.From, filters.To)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Bank/Accounts/Show", inertia.Props{
		"ledgerAccount": account, "movements": list, "filters": filters,
		"currencies": actions.CurrencyOptions(r), "balanceVisibilities": models.BalanceVisibilities,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.LedgerAccountForm]()
	if err != nil {
		return web.Fail(err)
	}
	ledger, err := actions.FromRoute[models.BankAccount](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateLedgerAccount(r, models.CurrentAccountID(r), ledger.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "LEDGER_ACCOUNT_SAVED")
	return web.RedirectRoute("ledger-accounts.show", &ledger)
}
