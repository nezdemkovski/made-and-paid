package identity

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type LoginStatus string

const (
	LoginSetupComplete LoginStatus = "Setup complete"
	LoginPasswordReset LoginStatus = "Your password has been reset."
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember,omitempty"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func showLogin(opts Options) web.Handler {
	return func(r *web.Request) *web.Response {
		mode, err := opts.Registration(r, SignUp{})
		if err != nil {
			return web.Fail(err)
		}
		return inertia.Render("Auth/Login", inertia.Props{"canSignUp": mode != RegistrationClosed})
	}
}

func logIn(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		if invalid, ok := errors.AsType[*web.InputError](err); ok && !r.ExpectsJSON() {
			for i := range invalid.Fields {
				if invalid.Fields[i].Field == "email" {
					invalid.Fields[i].Field = "password"
				}
			}
		}
		return web.Fail(err)
	}
	return signedIn(r)
}

func showChallenge(r *web.Request) *web.Response {
	user, err := auth.ChallengedUser[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.RedirectRoute("login")
	}
	return inertia.Render("Auth/TwoFactorChallenge")
}

func challenge(r *web.Request) *web.Response {
	form, err := r.Validate[TwoFactorCode]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.CompleteTwoFactorChallenge(r, form.Code); err != nil {
		return web.Fail(err)
	}
	return signedIn(r)
}

func signedIn(r *web.Request) *web.Response {
	if err := Record(r, r.User[models.User]().ID, SignedIn, r.UserAgent()); err != nil {
		return web.Fail(err)
	}
	return redirectHome(r)
}

func logOut(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.RedirectRoute("login")
}

func ShowUser(r *web.Request) *web.Response {
	user := r.User[models.User]()
	return inertia.Render("User/Show", inertia.Props{"user": user, "twoFactorEnabled": auth.HasTwoFactor(user), "minPasswordLength": MinPasswordLength})
}

func updateUser(ctx context.Context, id int64, values db.Values) error {
	_, err := model.Query[models.User]().WhereEq("id", id).Update(ctx, values)
	return err
}
