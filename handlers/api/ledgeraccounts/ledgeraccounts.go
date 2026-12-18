package ledgeraccounts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiresponse"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	list, err := actions.LedgerAccountsOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(list)
}

func Show(r *web.Request) *web.Response {
	return apiresponse.Show(r, "bank_account", actions.LedgerAccountOf)
}
