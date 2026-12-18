package scheduledemaildeliveries

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	email, err := actions.FromRoute[models.EmailMessage](r, "email")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SendScheduledEmailNow(r, models.CurrentAccountID(r), email.ID); err != nil {
		return web.Fail(err)
	}
	toast.FlashWith(r, "EMAIL_SENT", map[string]any{"kind": email.Kind, "to": email.To})
	return web.RedirectRoute("scheduled-emails.index")
}
