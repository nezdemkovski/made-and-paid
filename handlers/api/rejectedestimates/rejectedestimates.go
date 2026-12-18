package rejectedestimates

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Respond[models.Estimate](r, "estimate", actions.RejectEstimate, actions.EstimateDetailOf)
}

func Destroy(r *web.Request) *web.Response {
	return changes.Respond[models.Estimate](r, "estimate", actions.UndoEstimateRejection, actions.EstimateDetailOf)
}
