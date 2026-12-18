package inventorybatches

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Create(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	items, err := actions.ActiveStockItems(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	local, err := actions.LocalCurrency(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("InventoryBatches/Create", inertia.Props{
		"items": items, "movedOn": models.Today(r), "localCurrency": local, "currencies": actions.CurrencyOptions(r),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InventoryBatchForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.StoreInventoryBatch(r, models.CurrentAccountID(r), form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVENTORY_MOVES_CREATED")
	return web.RedirectRoute("inventory-moves.index")
}
