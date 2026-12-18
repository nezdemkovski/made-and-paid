package contactexports

import (
	"bytes"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	return inertia.Render("ContactExports/Index", inertia.Props{"formats": actions.ContactExportFormats})
}

func Show(r *web.Request) *web.Response {
	export, err := actions.ContactExportOf(r, models.CurrentAccountID(r), actions.ContactExportFormat(r.PathValue("format")))
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(export.FileName, bytes.NewReader(export.Data)).WithHeader("Content-Type", export.ContentType)
}
