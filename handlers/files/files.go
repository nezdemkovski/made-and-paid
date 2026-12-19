package files

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.FileUpload]()
	if err != nil {
		return web.Fail(err)
	}
	f, err := actions.StoreFile(r, models.CurrentAccountID(r), form.File)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "uploadedFile", f.Uploaded(actions.StructuredSuffix(r, models.CurrentAccountID(r))))
	return web.Back()
}

func Show(r *web.Request) *web.Response {
	f, err := actions.FromRoute[models.File](r)
	if err != nil {
		return web.Fail(err)
	}
	section, restricted, err := actions.FileSection(r, f)
	if err != nil {
		return web.Fail(err)
	}
	if restricted {
		if err := auth.Authorize(r, models.ViewSection(section)); err != nil {
			return web.Fail(err)
		}
	}
	return actions.FileResponse(r, f)
}

func Destroy(r *web.Request) *web.Response {
	f, err := actions.FromRoute[models.File](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteFile(r, models.CurrentAccountID(r), f.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "FILE_DELETED")
	return web.Back()
}
