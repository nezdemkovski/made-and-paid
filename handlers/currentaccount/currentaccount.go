package currentaccount

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type AccountChoice struct {
	AccountID int64 `json:"account_id"`
	Default   bool  `json:"default,omitempty"`
}

func (f *AccountChoice) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.AccountID, rule.Required))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[AccountChoice]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	m, ok, err := models.MembershipOf(r, user.ID, form.AccountID)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Fail(actions.ErrAccountNotFound)
	}

	if form.Default {
		if err := actions.MakeDefaultMembership(r, user.ID, m.ID); err != nil {
			return web.Fail(err)
		}
	}
	return web.Back().WithCookie(cookie.New(models.AccountCookie, strconv.FormatInt(m.AccountID, 10), models.AccountCookieLifetime))
}

func Destroy(r *web.Request) *web.Response {
	signedOut, err := actions.CloseAccount(r, models.CurrentAccountID(r), models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if signedOut {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}
		inertia.ClearHistory(r)
		toast.Flash(r, "ACCOUNT_CLOSED")
		return web.RedirectRoute("login").WithoutCookie(models.AccountCookie)
	}
	toast.Flash(r, "ACCOUNT_CLOSED")
	return web.RedirectRoute("accounts.index").WithoutCookie(models.AccountCookie)
}
