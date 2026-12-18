package bankaccounts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	list, err := actions.BankAccountListOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(list)
}
