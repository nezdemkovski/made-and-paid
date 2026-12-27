package inboxfiles

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	page, err := actions.InboxFilesOf(models.CurrentAccountID(r)).Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	suffix := actions.StructuredSuffix(r, models.CurrentAccountID(r))
	return web.JSON(page.Map(func(f models.File) models.InboxFile { return f.Inbox(suffix) }))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InboxUploadForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreInboxFile(r, models.CurrentAccountID(r), form.File)
	if err != nil {
		return web.Fail(err)
	}
	return inboxFile(r, id, http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	f, err := actions.InboxFileFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	return actions.FileResponse(r, f)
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
	return inboxFile(r, f.ID, http.StatusOK)
}

func Destroy(r *web.Request) *web.Response {
	f, err := actions.InboxFileFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteInboxFile(r, models.CurrentAccountID(r), f.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func inboxFile(r *web.Request, id int64, status int) *web.Response {
	f, err := actions.FindInboxFile(r, models.CurrentAccountID(r), id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(f.Inbox(actions.StructuredSuffix(r, models.CurrentAccountID(r)))).WithStatus(status)
}
