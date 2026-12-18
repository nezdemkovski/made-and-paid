package pricelist

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	removed, err := actions.DeletePriceList(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "removed", removed)
	return web.RedirectRoute("inventory-items.index")
}
