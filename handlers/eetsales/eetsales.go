package eetsales

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	page, err := actions.EetSalePageOf(r, models.CurrentAccountID(r), r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Bank/EetSales", inertia.Props{"sales": inertia.Live(page.WithQueryString(), events.AccountChanged{AccountID: models.CurrentAccountID(r)})})
}
