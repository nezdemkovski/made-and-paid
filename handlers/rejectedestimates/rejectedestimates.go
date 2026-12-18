package rejectedestimates

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Redirect[models.Estimate](r, "estimate", actions.RejectEstimate, "ESTIMATE_REJECTED", "estimates.show")
}

func Destroy(r *web.Request) *web.Response {
	return changes.Redirect[models.Estimate](r, "estimate", actions.UndoEstimateRejection, "ESTIMATE_REJECTION_UNDONE", "estimates.show")
}
