package apiauth

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Credential(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	token := auth.CurrentToken(r)
	if token == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}
	id, err := db.SelectOne[int64](db.Writer(r), "update api_credentials set last_used_at = ? where user_id = ? and client_id = ? returning id", date.Now(r), user.ID, token.Name)
	if db.IsNotFound(err) {
		return web.Fail(auth.ErrUnauthenticated)
	}
	if err != nil {
		return web.Fail(err)
	}
	return next(r.WithContext(actions.WithAPICredential(r.Context(), id)))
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
