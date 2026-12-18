package dealnextsteps

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	steps, err := actions.DealNextStepsOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Deals/NextSteps", inertia.Props{"steps": inertia.Live(steps, events.AccountChanged{AccountID: models.CurrentAccountID(r)})})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DealStepForm]()
	if err != nil {
		return web.Fail(err)
	}
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.StoreDealStep(r, models.CurrentAccountID(r), models.CurrentUser(r).ID, deal.ID, form); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("deals.show", &deal)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DealStepForm]()
	if err != nil {
		return web.Fail(err)
	}
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	step, err := actions.ChildFromRoute[models.DealNextStep](r, "deal_id", deal.ID, "step")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateDealStep(r, models.CurrentAccountID(r), models.CurrentUser(r).ID, deal.ID, step.ID, form); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("deals.show", &deal)
}

func Destroy(r *web.Request) *web.Response {
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	step, err := actions.ChildFromRoute[models.DealNextStep](r, "deal_id", deal.ID, "step")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteDealStep(r, models.CurrentAccountID(r), deal.ID, step.ID); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("deals.show", &deal)
}
