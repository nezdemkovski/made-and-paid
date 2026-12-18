package ownershipconfirmations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/identity"
)

type Confirmation struct {
	Name     string `json:"name,omitempty"`
	Password string `json:"password,omitempty"`
}

func (f *Confirmation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.Password, rule.Min(identity.MinPasswordLength), hash.Password),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Confirmation]()
	if err != nil {
		return web.Fail(err)
	}

	token := r.PathValue("token")
	created, err := actions.ConfirmTransfer(r, token, form.Name, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if created != nil {
		if err := auth.Login(r, created, false); err != nil {
			return web.Fail(err)
		}
	}
	return web.RedirectRoute("public-ownership-transfers.show", "token", token)
}
