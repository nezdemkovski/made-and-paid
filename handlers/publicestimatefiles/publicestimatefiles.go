package publicestimatefiles

import (
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	e, err := actions.EstimateByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	f, err := actions.AttachmentFromRoute(r, actions.EstimateFiles(e.ID))
	if err != nil {
		return web.Fail(err)
	}
	return actions.FileResponse(r, f)
}
