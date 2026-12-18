package completeddealsteps

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return complete(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return complete(r, false)
}

func complete(r *web.Request, done bool) *web.Response {
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	step, err := actions.ChildFromRoute[models.DealNextStep](r, "deal_id", deal.ID, "step")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CompleteDealStep(r, models.CurrentAccountID(r), deal.ID, step.ID, done); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("deals.show", &deal)
}
