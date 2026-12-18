package estimatedrafts

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
	"app/support/toast"
)

func Index(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	return inertia.Render("EstimateDrafts/Index", inertia.Props{
		"drafts": func(ctx context.Context) (actions.Drafts, error) { return actions.EstimateDraftsOf(ctx, accountID) },
	})
}

func Update(r *web.Request) *web.Response {
	if _, err := changes.Apply[models.Estimate](r, "estimate", actions.KeepEstimateDraft); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DRAFT_KEPT")
	return web.RedirectRoute("estimate-drafts.index")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := changes.Apply[models.Estimate](r, "estimate", actions.DeleteEstimateDraft); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DRAFT_DELETED")
	return web.RedirectRoute("estimate-drafts.index")
}
