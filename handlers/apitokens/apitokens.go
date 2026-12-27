package apitokens

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Index(r *web.Request) *web.Response {
	tokens, err := auth.Tokens(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("ApiTokens/Index", inertia.Props{"tokens": tokens})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.APITokenForm]()
	if err != nil {
		return web.Fail(err)
	}
	token, err := actions.CreateAPIToken(r, models.CurrentUser(r), form)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "issuedAPIToken", map[string]string{"name": token.Token.Name, "token": token.PlainText()})
	toast.Flash(r, "API_TOKEN_CREATED")
	return web.RedirectRoute("api-tokens.index")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("token")
	if err != nil {
		return web.Abort(404)
	}
	if err := actions.RevokeAPIToken(r, models.CurrentUser(r), id); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "API_TOKEN_REVOKED")
	return web.RedirectRoute("api-tokens.index")
}
