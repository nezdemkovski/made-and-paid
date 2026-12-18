package identity

import (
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
	"app/support/apierr"
	"app/support/toast"
)

type Enrolment struct {
	URI    string `json:"uri"`
	Secret string `json:"secret"`
}

func showTwoFactor(r *web.Request) *web.Response {
	user := r.User[models.User]()
	var enrolment *Enrolment
	if user.TwoFactorSecret != nil && !user.HasTwoFactor() {
		enrolment = &Enrolment{URI: totp.URI(issuer(r), user.Email, user.TwoFactorSecret.Value), Secret: user.TwoFactorSecret.Value}
	}
	return inertia.Render("User/TwoFactor", inertia.Props{"enabled": user.HasTwoFactor(), "enrolment": enrolment})
}

func enableTwoFactor(r *web.Request) *web.Response {
	if _, err := r.Validate[PasswordConfirmation](); err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	if user.HasTwoFactor() {
		return web.Fail(apierr.Conflict("TWO_FACTOR_ALREADY_ENABLED", "Two-factor authentication is already enabled"))
	}
	secret, codes := totp.NewSecret(), recovery.NewCodes()
	err := updateUser(r, user.ID, db.Values{
		"two_factor_secret":         secret,
		"two_factor_recovery_codes": codes,
		"two_factor_confirmed_at":   nil,
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "recoveryCodes", codes)
	return web.RedirectRoute("user.two-factor.show")
}

type TwoFactorCode struct {
	Code string `json:"code"`
}

func (f *TwoFactorCode) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required))
}

func confirmTwoFactor(r *web.Request) *web.Response {
	form, err := r.Validate[TwoFactorCode]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Find[models.User](r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}
	if user.TwoFactorSecret == nil || user.TwoFactorRecoveryCodes == nil || user.HasTwoFactor() {
		return web.Fail(apierr.Conflict("TWO_FACTOR_NOT_PENDING", "Start enabling two-factor authentication first"))
	}
	if !totp.Verify(user.TwoFactorSecret.Value, form.Code, date.Now(r)) {
		return web.Invalid("code", "The two-factor code is invalid.")
	}
	if err := updateUser(r, user.ID, db.Values{"two_factor_confirmed_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}
	if err := Record(r, user.ID, TwoFactorEnabled, ""); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "recoveryCodes", user.TwoFactorRecoveryCodes.Value)
	toast.Flash(r, "TWO_FACTOR_ENABLED")
	return web.RedirectRoute("user.two-factor.show")
}

func disableTwoFactor(r *web.Request) *web.Response {
	if _, err := r.Validate[PasswordConfirmation](); err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	err := updateUser(r, user.ID, db.Values{
		"two_factor_secret":         nil,
		"two_factor_recovery_codes": nil,
		"two_factor_confirmed_at":   nil,
	})
	if err != nil {
		return web.Fail(err)
	}
	if user.HasTwoFactor() {
		if err := Record(r, user.ID, TwoFactorDisabled, ""); err != nil {
			return web.Fail(err)
		}
	}
	toast.Flash(r, "TWO_FACTOR_DISABLED")
	return web.RedirectRoute("user.two-factor.show")
}

func regenerateRecoveryCodes(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if !user.HasTwoFactor() {
		return web.Fail(apierr.Conflict("TWO_FACTOR_DISABLED", "Two-factor authentication is disabled"))
	}
	codes := recovery.NewCodes()
	if err := updateUser(r, user.ID, db.Values{"two_factor_recovery_codes": codes}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "recoveryCodes", codes)
	return web.RedirectRoute("user.two-factor.show")
}
