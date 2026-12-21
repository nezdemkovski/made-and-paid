package identity

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/apierr"
)

type Registration uint8

const (
	RegistrationClosed Registration = iota
	RegistrationOpen
	RegistrationSetup
)

func (opts Options) Registration(ctx context.Context, form SignUp) (Registration, error) {
	if opts.CanSignUp == nil {
		return RegistrationOpen, nil
	}
	allowed, err := opts.CanSignUp(ctx, form)
	if err != nil {
		return RegistrationClosed, err
	}
	if allowed {
		return RegistrationOpen, nil
	}
	if form.Invitation != "" {
		return RegistrationClosed, nil
	}
	empty, err := NeedsSetup(ctx)
	if err != nil || !empty {
		return RegistrationClosed, err
	}
	return RegistrationSetup, nil
}

type SignUp struct {
	FirstOwner    bool   `json:"first_owner,omitempty"`
	Country       string `json:"country,omitempty" transform:"uppercase"`
	TimeZone      string `json:"time_zone,omitempty"`
	LocalCurrency string `json:"local_currency,omitempty" transform:"uppercase"`
	Name          string `json:"name"`
	Email         string `json:"email" transform:"lowercase"`
	Password      string `json:"password"`
	Invitation    string `json:"invitation,omitempty"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TimeZone, rule.Timezone),
		rule.Field(&f.LocalCurrency, rule.When(models.CompanyDefaults[f.Country].ConfirmCurrency, rule.Required), rule.In(models.CompanyDefaults[f.Country].LocalCurrency)),
		rule.Field(&f.Country, rule.When(f.Invitation == "", rule.Required), rule.In(models.CompanyCountries...)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(MinPasswordLength), hash.Password),
	)
}

type UserRegistered struct {
	TimeZone   string
	Country    string
	UserID     int64
	Name       string
	Email      string
	Invitation string
}

type invitationQuery struct {
	Invitation string `json:"invitation,omitempty"`
}

func (q *invitationQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Invitation, rule.Regex(`^[A-Za-z0-9_-]+$`)))
}

func showSignUp(opts Options) web.Handler {
	return func(r *web.Request) *web.Response {
		q, err := r.Query[invitationQuery]()
		if err != nil {
			return web.Fail(err)
		}
		if q.Invitation != "" && opts.InvitationRoute != "" {
			return web.RedirectRoute(opts.InvitationRoute, "token", q.Invitation)
		}
		mode, err := opts.Registration(r, SignUp{})
		if err != nil {
			return web.Fail(err)
		}
		if mode == RegistrationClosed {
			return web.RedirectRoute("login")
		}
		return inertia.Render("Auth/Register", inertia.Props{"setup": mode == RegistrationSetup, "minPasswordLength": MinPasswordLength, "countryDefaults": models.CompanyDefaults, "countries": models.CompanyCountries})
	}
}

func signUp(opts Options) web.Handler {
	return func(r *web.Request) *web.Response {
		form, err := r.Validate[SignUp]()
		if err != nil {
			return web.Fail(err)
		}
		mode, err := opts.Registration(r, form)
		if err != nil {
			return web.Fail(err)
		}
		var user models.User
		switch mode {
		case RegistrationSetup:
			user, err = CreateOwner(r, form)
		case RegistrationOpen:
			user, err = RegisterUser(r, form)
		}
		if mode == RegistrationClosed || errors.Is(err, ErrAlreadyInstalled) {
			if form.FirstOwner {
				return web.RedirectRoute("login").With("status", "Setup complete")
			}
			return web.Fail(apierr.New(http.StatusUnprocessableEntity, "SIGNUP_CLOSED", "Sign-up is closed").On("email"))
		}
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Login(r, &user, false); err != nil {
			return web.Fail(err)
		}
		return redirectHome(r)
	}
}

func RegisterUser(parent context.Context, form SignUp) (models.User, error) {
	var user models.User
	err := db.Transaction(parent, func(ctx context.Context) error {
		var err error
		if user, err = CreateUser(ctx, form.Name, form.Email, form.Password); err != nil {
			return err
		}
		return event.Dispatch(ctx, UserRegistered{Country: form.Country, TimeZone: form.TimeZone, UserID: user.ID, Name: user.Name, Email: user.Email, Invitation: form.Invitation})
	})
	return user, err
}
