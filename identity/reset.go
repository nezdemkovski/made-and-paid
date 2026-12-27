package identity

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type ForgotPassword struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func showForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", inertia.Props{"mailAvailable": services.HasSystemMail(r)})
}

func sendResetLink(r *web.Request) *web.Response {
	if !services.HasSystemMail(r) {
		return web.RedirectRoute("password.request")
	}
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "If the email belongs to an account, a reset link is on its way.")
}

type resetQuery struct {
	Email string `json:"email,omitempty"`
}

func showReset(r *web.Request) *web.Response {
	q, err := r.Query[resetQuery]()
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Auth/ResetPassword", inertia.Props{"token": r.PathValue("token"), "email": q.Email, "minPasswordLength": MinPasswordLength})
}

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(MinPasswordLength), hash.Password).Label("validation.fields.new_password"),
	)
}

func resetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := Record(r, user.ID, PasswordReset, ""); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("login").With("status", string(LoginPasswordReset))
}
