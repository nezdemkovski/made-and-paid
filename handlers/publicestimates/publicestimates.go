package publicestimates

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	e, err := actions.EstimateByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MarkEstimateViewed(r, e, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	page, err := actions.PublicEstimateOf(r, e)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("PublicEstimates/Show", inertia.Props{"estimate": page.Estimate, "attachments": page.Attachments})
}
