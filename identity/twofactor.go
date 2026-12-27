package identity

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/toast"
)

type Enrolment struct {
	QRCode string `json:"qrCode"`
	Secret string `json:"secret"`
}

func showTwoFactor(r *web.Request) *web.Response {
	pending, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}
	var enrolment *Enrolment
	if pending != nil {
		svg, err := pending.QRCodeSVG()
		if err != nil {
			return web.Fail(err)
		}
		enrolment = &Enrolment{QRCode: svg, Secret: pending.Secret()}
	}
	return inertia.Render("User/TwoFactor", inertia.Props{"enabled": auth.HasTwoFactor(r.User[models.User]()), "enrolment": enrolment})
}

func enableTwoFactor(r *web.Request) *web.Response {
	if err := auth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("user.two-factor.show")
}

type TwoFactorCode struct {
	Code string `json:"code"`
}

func (f *TwoFactorCode) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required).Label("validation.fields.confirmation_code"))
}

func confirmTwoFactor(r *web.Request) *web.Response {
	form, err := r.Validate[TwoFactorCode]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.ConfirmTwoFactor(r, form.Code); err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	if err := Record(r, user.ID, TwoFactorEnabled, ""); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "recoveryCodes", user.TwoFactorCredentials().RecoveryCodes())
	toast.Flash(r, "TWO_FACTOR_ENABLED")
	return web.RedirectRoute("user.two-factor.show")
}

func disableTwoFactor(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if err := auth.DisableTwoFactor(r); err != nil {
		return web.Fail(err)
	}
	if auth.HasTwoFactor(user) {
		if err := Record(r, user.ID, TwoFactorDisabled, ""); err != nil {
			return web.Fail(err)
		}
	}
	toast.Flash(r, "TWO_FACTOR_DISABLED")
	return web.RedirectRoute("user.two-factor.show")
}

func regenerateRecoveryCodes(r *web.Request) *web.Response {
	if err := auth.RegenerateRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}
	if credentials := r.User[models.User]().TwoFactorCredentials(); credentials != nil {
		inertia.Flash(r, "recoveryCodes", credentials.RecoveryCodes())
	}
	return web.RedirectRoute("user.two-factor.show")
}
