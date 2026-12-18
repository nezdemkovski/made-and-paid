package publicinvoicefiles

import (
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	i, err := actions.InvoiceByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	f, err := actions.AttachmentFromRoute(r, actions.InvoiceFiles(i.ID))
	if err != nil {
		return web.Fail(err)
	}
	return actions.FileResponse(r, f)
}
