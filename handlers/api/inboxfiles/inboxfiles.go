package inboxfiles

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const perPage = 40

type InboxUpload struct {
	File       *web.Upload `json:"file"`
	Attachment string      `json:"attachment"`
	Filename   string      `json:"filename"`
	data       []byte
}

func (f *InboxUpload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.When(f.Attachment == "", rule.Required), rule.File, rule.Max(actions.InboxMaxFileKilobytes)),
		rule.Field(&f.Attachment, rule.Func(func(_ context.Context, field validation.Field) error {
			data, ok := decodeDataURL(field.String())
			if !ok {
				return field.Fail("The :attribute must be a base64 data URL.")
			}
			if len(data) > actions.InboxMaxFileKilobytes<<10 {
				return field.Fail("The :attribute may not be greater than 4096 kilobytes.")
			}
			f.data = data
			return nil
		})),
		rule.Field(&f.Filename, rule.Max(255)),
	)
}

func decodeDataURL(s string) ([]byte, bool) {
	meta, payload, found := strings.Cut(strings.TrimPrefix(s, "data:"), ",")
	if !found || !strings.HasPrefix(s, "data:") || !strings.HasSuffix(meta, ";base64") {
		return nil, false
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	return data, err == nil && len(data) > 0
}

func Index(r *web.Request) *web.Response {
	page, err := actions.InboxFilesOf(models.CurrentAccountID(r)).Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	suffix := actions.StructuredSuffix(r, models.CurrentAccountID(r))
	return web.JSON(page.Map(func(f models.File) models.InboxFile { return f.Inbox(suffix) }))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[InboxUpload]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	var id int64
	if form.File != nil {
		id, err = actions.StoreInboxFile(r, accountID, form.File)
	} else {
		id, err = actions.StoreInboxData(r, accountID, form.Filename, form.data)
	}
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
