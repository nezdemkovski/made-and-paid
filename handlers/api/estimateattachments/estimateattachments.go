package estimateattachments

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	estimate, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := actions.AttachmentFromRoute(r, actions.EstimateFiles(estimate.ID))
	if err != nil {
		return web.Fail(err)
	}
	return actions.FileResponse(r, f)
}
