package oauthtokens

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
)

type TokenRequest struct {
	GrantType    string `json:"grant_type"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

func (f *TokenRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.GrantType, rule.Required, rule.In("client_credentials")))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TokenRequest]()
	if err != nil {
		return web.Fail(err)
	}
	clientID, clientSecret, basic := r.BasicAuth()
	if !basic {
		clientID, clientSecret = form.ClientID, form.ClientSecret
	}
	token, err := actions.IssueAccessToken(r, clientID, clientSecret)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(token).WithHeader("Cache-Control", "no-store")
}
