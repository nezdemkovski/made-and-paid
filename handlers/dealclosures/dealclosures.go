package dealclosures

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DealClosure]()
	if err != nil {
		return web.Fail(err)
	}
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CloseDeal(r, models.CurrentAccountID(r), deal.ID, form.Status); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("deals.show", &deal)
}

func Destroy(r *web.Request) *web.Response {
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReopenDeal(r, models.CurrentAccountID(r), deal.ID); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("deals.show", &deal)
}
