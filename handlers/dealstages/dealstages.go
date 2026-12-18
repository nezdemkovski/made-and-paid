package dealstages

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DealStageChange]()
	if err != nil {
		return web.Fail(err)
	}
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MoveDealToStage(r, models.CurrentAccountID(r), deal.ID, form.DealStageID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
