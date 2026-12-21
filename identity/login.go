package identity

import (
	"context"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/identity/internal/recovery"
	"app/identity/totp"
	"app/models"
)

type LoginStatus string

const (
	LoginSetupComplete LoginStatus = "Setup complete"
	LoginPasswordReset LoginStatus = "Your password has been reset."
)

const (
	pendingUser     = "identity.pending_user"
	pendingSince    = "identity.pending_since"
	pendingRemember = "identity.pending_remember"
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
	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", "These credentials do not match our records.")
	}
	if user.HasTwoFactor() {
		r.Session().Put(pendingUser, strconv.FormatInt(user.ID, 10))
		putTime(r, pendingSince)
		r.Session().Put(pendingRemember, form.Remember)
		return web.RedirectRoute("two-factor.login")
	}
	return signIn(r, user, form.Remember)
}

type Challenge struct {
	Code         string `json:"code,omitempty"`
	RecoveryCode string `json:"recovery_code,omitempty"`
}

func (f *Challenge) Rules() validation.Rules {
	return validation.For(f)
}

func showChallenge(r *web.Request) *web.Response {
	_, ok, err := pendingLogin(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.RedirectRoute("login")
	}
	return inertia.Render("Auth/TwoFactorChallenge")
}

func challenge(r *web.Request) *web.Response {
	form, err := r.Validate[Challenge]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Code == "" && form.RecoveryCode == "" {
		return web.Invalid("code", "Enter the code from your app or a recovery code.")
	}
	user, ok, err := pendingLogin(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Invalid("code", "Log in with your password first.")
	}
	if form.Code != "" {
		if !totp.Verify(user.TwoFactorSecret.Value, form.Code, date.Now(r)) {
			return web.Invalid("code", "The two-factor code is invalid.")
		}
	} else {
		user, err = redeemRecoveryCode(r, user.ID, form.RecoveryCode)
		if err != nil {
			return web.Fail(err)
		}
		if user == nil {
			return web.Invalid("recovery_code", "The recovery code is invalid.")
		}
	}
	remember := r.Session().ValueOr(pendingRemember, false)
	r.Session().Forget(pendingUser, pendingSince, pendingRemember)
	return signIn(r, user, remember)
}

func redeemRecoveryCode(ctx context.Context, userID int64, code string) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		user, err := model.Query[models.User]().LockForUpdate().Find(ctx, userID)
		if err != nil {
			return nil, err
		}
		if !user.HasTwoFactor() || user.TwoFactorRecoveryCodes == nil {
			return nil, nil
		}
		left, ok := recovery.Redeem(user.TwoFactorRecoveryCodes.Value, code)
		if !ok {
			return nil, nil
		}
		user.TwoFactorRecoveryCodes.Value = left
		return &user, updateUser(ctx, user.ID, db.Values{"two_factor_recovery_codes": left})
	})
}

func pendingLogin(r *web.Request) (*models.User, bool, error) {
	id := r.Session().ValueOr(pendingUser, "")
	if id == "" || !within(r, pendingSince, pendingLoginTTL) {
		return nil, false, nil
	}
	user, err := model.Find[models.User](r, id)
	if db.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &user, user.HasTwoFactor(), nil
}

func signIn(r *web.Request, user *models.User, remember bool) *web.Response {
	if err := auth.Login(r, user, remember); err != nil {
		return web.Fail(err)
	}
	if err := Record(r, user.ID, SignedIn, r.UserAgent()); err != nil {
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
	return inertia.Render("User/Show", inertia.Props{"user": user, "minPasswordLength": MinPasswordLength})
}

func updateUser(ctx context.Context, id int64, values db.Values) error {
	_, err := model.Query[models.User]().WhereEq("id", id).Update(ctx, values)
	return err
}
