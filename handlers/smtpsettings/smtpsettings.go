package smtpsettings

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/identity"
	"app/models"
	"app/support/emails"
	"app/support/toast"
)

type PresetQuery struct {
	Email string `json:"email,omitempty"`
}

func Edit(r *web.Request) *web.Response {
	if !identity.PasswordConfirmed(r) {
		return inertia.Render("SmtpSettings/Edit", inertia.Props{})
	}
	accountID := models.CurrentAccountID(r)
	s, err := actions.SmtpSettingsViewOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("SmtpSettings/Edit", inertia.Props{
		"settings": s,
		"smtpPreset": inertia.Optional(func(ctx context.Context) (emails.SmtpPreset, error) {
			q, err := r.Query[PresetQuery]()
			if err != nil {
				return emails.SmtpPreset{}, err
			}
			if q.Email == "" && s.AccountEmail != nil {
				q.Email = *s.AccountEmail
			}
			return emails.PresetFor(q.Email), nil
		}),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.SmtpForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetSmtp(r, models.CurrentAccountID(r), form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "SMTP_ENABLED")
	return web.RedirectRoute("email-settings.show")
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.DisableSmtp(r, models.CurrentAccountID(r)); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "SMTP_DISABLED")
	return web.RedirectRoute("email-settings.show")
}
