package identity

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func RequirePassword() []web.Middleware {
	return []web.Middleware{auth.RequirePassword{}, web.MiddlewareFunc(continueInertia)}
}

func continueInertia(r *web.Request, next web.Next) *web.Response {
	if r.Header.Get("X-Inertia") == "true" && r.Header.Get("Accept") == "application/json" {
		r.Header.Set("Accept", "text/html")
	}
	return next(r)
}

type ConfirmPassword struct {
	Password string `json:"password"`
}

func (f *ConfirmPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

func confirmPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.ConfirmPassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.NoContent()
	}
	return auth.RedirectIntendedRoute("dashboard")
}
