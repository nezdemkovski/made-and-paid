package inventorymoves

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/apierr"
	"app/support/toast"
)

type InventoryMoveFrom struct {
	From int64 `json:"from,omitempty"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.InventoryMonthQuery]()
	if err != nil {
		return web.Fail(err)
	}
	o, err := actions.InventoryMovesOverviewOf(r, models.CurrentAccountID(r), q)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("InventoryMoves/Index", inertia.Props{"overview": o})
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[InventoryMoveFrom]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	item, err := actions.FromRoute[models.InventoryItem](r)
	if err != nil {
		return web.Fail(err)
	}
	values, err := actions.InventoryMoveValuesOf(r, accountID, item.ID, q.From, false)
	if err != nil {
		return web.Fail(err)
	}
	return renderForm(r, "InventoryMoves/Create", inertia.Props{"item": item, "values": values})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InventoryMoveForm]()
	if err != nil {
		return web.Fail(err)
	}
	item, err := actions.FromRoute[models.InventoryItem](r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.StoreInventoryMove(r, models.CurrentAccountID(r), item.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVENTORY_MOVE_CREATED")
	return web.RedirectRoute("inventory-items.show", &item)
}

func Edit(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	m, err := actions.FromRoute[models.InventoryMove](r)
	if err != nil {
		return web.Fail(err)
	}
	values, err := actions.InventoryMoveValuesOf(r, accountID, m.InventoryItemID, m.ID, true)
	if err != nil {
		return web.Fail(err)
	}
	item, err := actions.Find[models.InventoryItem](r, accountID, m.InventoryItemID)
	if err != nil {
		return web.Fail(err)
	}
	return renderForm(r, "InventoryMoves/Edit", inertia.Props{"item": item, "move": m, "values": values})
}

func renderForm(r *web.Request, page string, props inertia.Props) *web.Response {
	q, err := r.Query[actions.InventoryPriceQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	props["currencies"] = actions.CurrencyOptions(r)
	props["localPrice"] = inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.InventoryLocalPrice, error) {
		return actions.InventoryLocalPriceOf(ctx, accountID, q)
	}))
	return inertia.Render(page, props)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InventoryMoveForm]()
	if err != nil {
		return web.Fail(err)
	}
	move, err := actions.FromRoute[models.InventoryMove](r)
	if err != nil {
		return web.Fail(err)
	}
	itemID, err := actions.UpdateInventoryMove(r, models.CurrentAccountID(r), move.ID, form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVENTORY_MOVE_SAVED")
	return web.RedirectRoute("inventory-items.show", "inventory_item", itemID)
}

func Destroy(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	m, err := actions.FromRoute[models.InventoryMove](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteInventoryMove(r, accountID, m.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVENTORY_MOVE_DELETED")
	return web.RedirectRoute("inventory-items.show", "inventory_item", m.InventoryItemID)
}
