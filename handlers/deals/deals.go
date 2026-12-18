package deals

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/handlers/documentforms"
	"app/models"
	"app/support/toast"
)

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.DealFilters]()
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.DealsOf(r, models.CurrentAccountID(r), q)
	if err != nil {
		return web.Fail(err)
	}
	status := q.Status
	if status == "" {
		status = models.DealOpen
	}
	return inertia.Render("Deals/Index", inertia.Props{"deals": inertia.Live(list, events.AccountChanged{AccountID: models.CurrentAccountID(r)}), "status": status})
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[actions.DealPrefillQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	values, err := actions.DealPrefillOf(r, accountID, q)
	if err != nil {
		return web.Fail(err)
	}
	flows, err := actions.DealFlowsOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	if len(flows) == 0 {
		return web.RedirectRoute("deal-flows.create")
	}
	return renderForm(r, "Deals/Create", accountID, inertia.Props{"values": values, "flows": flows})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DealForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreDeal(r, models.CurrentAccountID(r), models.CurrentUser(r).ID, form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DEAL_CREATED")
	return web.RedirectRoute("deals.show", "deal", id)
}

func Show(r *web.Request) *web.Response {
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	detail, err := actions.DealDetailOf(r, models.CurrentAccountID(r), deal.ID, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Deals/Show", inertia.Props{"deal": inertia.Live(detail, events.AccountChanged{AccountID: models.CurrentAccountID(r)})})
}

func Edit(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	flows, err := actions.DealFlowsOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	return renderForm(r, "Deals/Edit", accountID, inertia.Props{"deal": deal, "flows": flows})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DealChanges]()
	if err != nil {
		return web.Fail(err)
	}
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateDeal(r, models.CurrentAccountID(r), deal.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DEAL_SAVED")
	return web.RedirectRoute("deals.show", &deal)
}

func Destroy(r *web.Request) *web.Response {
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteDeal(r, models.CurrentAccountID(r), deal.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DEAL_DELETED")
	return web.RedirectRoute("deal-board.show")
}

func contactOptions(accountID int64) func(context.Context) ([]actions.ContactOption, error) {
	return func(ctx context.Context) ([]actions.ContactOption, error) {
		return actions.ContactOptionsOf(ctx, accountID)
	}
}

func renderForm(r *web.Request, page string, accountID int64, props inertia.Props) *web.Response {
	lookups, err := r.Query[documentforms.Lookups]()
	if err != nil {
		return web.Fail(err)
	}
	props["contacts"] = contactOptions(accountID)
	props["currencies"] = actions.CurrencyOptions(r)
	props["exchangeRate"] = lookups.ExchangeRate(accountID)
	return inertia.Render(page, props)
}
