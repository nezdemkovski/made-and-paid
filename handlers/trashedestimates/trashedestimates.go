package trashedestimates

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
	"app/support/toast"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	page, err := actions.TrashedEstimatesOf(r, models.CurrentAccountID(r), r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("TrashedEstimates/Index", inertia.Props{
		"estimates": page.WithQueryString().OnEachSide(4),
	})
}

func Update(r *web.Request) *web.Response {
	return changes.Redirect[models.Estimate](r, "estimate", actions.RestoreEstimate, "ESTIMATE_RESTORED", "estimates.show")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := changes.Apply[models.Estimate](r, "estimate", actions.DeleteEstimate); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "ESTIMATE_DELETED")
	return web.RedirectRoute("trashed-estimates.index")
}
