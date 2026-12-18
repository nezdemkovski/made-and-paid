package sentestimates

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Respond[models.Estimate](r, "estimate", actions.MarkEstimateSent, actions.EstimateDetailOf)
}
