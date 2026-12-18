package inboxfiles

import (
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type InboxUpload struct {
	File *web.Upload `json:"file"`
}

func (f *InboxUpload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.File, rule.Max(actions.InboxMaxFileKilobytes)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[InboxUpload]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.StoreInboxFile(r, models.CurrentAccountID(r), form.File); err != nil {
		return web.Fail(err)
	}
	toast.FlashWith(r, "INBOX_FILE_UPLOADED", map[string]any{"name": form.File.Name})
	return web.RedirectRoute("inbox.show")
}

func Show(r *web.Request) *web.Response {
	f, err := actions.InboxFileFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.DiskFile(storage.From(r), f.Path).WithHeader("Content-Type", f.MimeType)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InboxNoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	f, err := actions.InboxFileFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateInboxNote(r, models.CurrentAccountID(r), f.ID, form.Note); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INBOX_NOTE_SAVED")
	return web.RedirectRoute("inbox.show")
}

func Destroy(r *web.Request) *web.Response {
	f, err := actions.InboxFileFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteInboxFile(r, models.CurrentAccountID(r), f.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INBOX_FILE_DELETED")
	return web.RedirectRoute("inbox.show")
}
