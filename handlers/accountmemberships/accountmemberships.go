package accountmemberships

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Destroy(r *web.Request) *web.Response {
	m, err := actions.MembershipFromRoute(r, models.CurrentUser(r).ID, "account")
	if err != nil {
		return web.Fail(err)
	}

	loginDeleted, err := actions.LeaveAccount(r, m)
	if err != nil {
		return web.Fail(err)
	}
	if loginDeleted {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}
		inertia.ClearHistory(r)
		toast.Flash(r, "ACCOUNT_LEFT")
		return web.RedirectRoute("login").WithoutCookie(models.AccountCookie)
	}
	toast.Flash(r, "ACCOUNT_LEFT")
	return web.RedirectRoute("accounts.index")
}
