package inboxattachments

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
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
	accountID := models.CurrentAccountID(r)
	if err := actions.AttachInboxFile(r, accountID, f.ID, form.ExpenseID); err != nil {
		return web.Fail(err)
	}
	d, err := actions.ExpenseDetailOf(r, accountID, form.ExpenseID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(d).WithStatus(http.StatusCreated)
}
