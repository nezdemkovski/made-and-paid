package orderedestimates

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Redirect[models.Estimate](r, "estimate", actions.OrderEstimate, "ESTIMATE_ORDERED", "estimates.show")
}

func Destroy(r *web.Request) *web.Response {
	return changes.Redirect[models.Estimate](r, "estimate", actions.CancelEstimateOrder, "ESTIMATE_ORDER_CANCELLED", "estimates.show")
}
