package scheduledemails

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Index(r *web.Request) *web.Response {
	list, err := actions.ScheduledEmailsOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("ScheduledEmails/Index", inertia.Props{"emails": list})
}

func Destroy(r *web.Request) *web.Response {
	email, err := actions.FromRoute[models.EmailMessage](r, "email")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CancelScheduledEmail(r, models.CurrentAccountID(r), email.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EMAIL_CANCELLED")
	return web.RedirectRoute("scheduled-emails.index")
}
