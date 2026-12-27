package apiauth

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Token(r *web.Request, next web.Next) *web.Response {
	if auth.CurrentToken(r) == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}
	return next(r)
}

func Account(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	membership, err := actions.MembershipFromRoute(r, user.ID, "account")
	if err != nil {
		return web.Fail(err)
	}
	ctx, err := actions.EnterAccountAs(r.Context(), membership, user)
	if err != nil {
		return web.Fail(err)
	}
	r = r.WithContext(ctx)
	if err := actions.CountAPIRequest(r, membership.AccountID); err != nil {
		return web.Fail(err)
	}
	return next(r)
}
