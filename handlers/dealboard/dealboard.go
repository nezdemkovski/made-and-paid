package dealboard

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type DealBoardQuery struct {
	DealFlowID int64 `json:"deal_flow_id,omitempty"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[DealBoardQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	return inertia.Render("Deals/Board", inertia.Props{
		"board": inertia.Lazy(func(ctx context.Context) (actions.DealBoard, error) {
			return actions.DealBoardOf(ctx, accountID, q.DealFlowID)
		}).Live(events.AccountChanged{AccountID: accountID}),
	})
}
