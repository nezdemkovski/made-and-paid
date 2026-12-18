package accounts

import (
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	account, err := actions.APIAccountOf(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(account)
}
