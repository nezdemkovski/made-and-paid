package unpairedmovements

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[actions.UnpairedFilters]()
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.UnpairedMovements(r, models.CurrentAccountID(r), filters.Direction)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Bank/Unpaired/Index", inertia.Props{"movements": list, "filters": filters})
}
