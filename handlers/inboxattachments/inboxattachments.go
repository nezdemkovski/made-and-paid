package inboxattachments

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InboxAttachmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	f, err := actions.InboxFileFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.AttachInboxFile(r, models.CurrentAccountID(r), f.ID, form.ExpenseID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INBOX_FILE_ATTACHED")
	return web.RedirectRoute("expenses.show", "expense", form.ExpenseID)
}
