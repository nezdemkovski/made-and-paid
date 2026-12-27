package identity

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func PasswordConfirmed(r *web.Request) bool {
	check := r.Request.WithContext(r.Context())
	check.Header = http.Header{"Accept": {"application/json"}}
	allowed := web.NoContent()
	result := auth.RequirePassword{}.Handle(r.WithHTTP(check), func(*web.Request) *web.Response { return allowed })
	return result == allowed
}

type ConfirmPassword struct {
	Password string `json:"password"`
	Inline   bool   `json:"inline,omitempty"`
}

func (f *ConfirmPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

func showConfirmPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ConfirmPassword")
}

func confirmPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.ConfirmPassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	if form.Inline {
		return web.Back()
	}
	return auth.RedirectIntendedRoute("dashboard")
}
