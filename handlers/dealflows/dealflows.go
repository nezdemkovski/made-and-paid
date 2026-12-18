package dealflows

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/support/toast"
)

func workspace(r *web.Request, component string, props inertia.Props) *web.Response {
	flows, err := actions.DealFlowsOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	props["flows"] = inertia.Live(flows, events.AccountChanged{AccountID: models.CurrentAccountID(r)})
	return inertia.Render(component, props)
}

func Index(r *web.Request) *web.Response {
	return workspace(r, "DealFlows/Index", inertia.Props{})
}

func Create(r *web.Request) *web.Response {
	values, err := actions.DealFlowPrefillOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return workspace(r, "DealFlows/Create", inertia.Props{"values": values})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DealFlowForm]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	id, err := actions.StoreDealFlow(r, accountID, form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DEAL_FLOW_CREATED")
	flows, err := actions.DealFlowCountOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	if flows == 1 {
		return web.RedirectRoute("deals.create")
	}
	inertia.Flash(r, "savedFlowId", id)
	return web.RedirectRoute("deal-flows.index")
}

func Edit(r *web.Request) *web.Response {
	flow, err := actions.FromRoute[models.DealFlow](r)
	if err != nil {
		return web.Fail(err)
	}
	view, err := actions.DealFlowOf(r, models.CurrentAccountID(r), flow.ID)
	if err != nil {
		return web.Fail(err)
	}
	return workspace(r, "DealFlows/Edit", inertia.Props{"flow": view})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DealFlowForm]()
	if err != nil {
		return web.Fail(err)
	}
	flow, err := actions.FromRoute[models.DealFlow](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateDealFlow(r, models.CurrentAccountID(r), flow.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DEAL_FLOW_SAVED")
	inertia.Flash(r, "savedFlowId", flow.ID)
	return web.RedirectRoute("deal-flows.index")
}

func Destroy(r *web.Request) *web.Response {
	flow, err := actions.FromRoute[models.DealFlow](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteDealFlow(r, models.CurrentAccountID(r), flow.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DEAL_FLOW_DELETED")
	return web.RedirectRoute("deal-flows.index")
}
