package inventoryitems

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/support/toast"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.InventoryFilters]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	changed := events.AccountChanged{AccountID: accountID}
	page := r.Page(perPage)
	return inertia.Render("Inventory/Index", inertia.Props{
		"items": inertia.Lazy(func(ctx context.Context) (*pagination.Paginator[actions.InventoryItemView], error) {
			items, err := actions.InventoryItemsOf(ctx, accountID, actions.InventoryItemListQuery{Filter: q.Filter, Q: q.Q}, page)
			if err != nil {
				return nil, err
			}
			return items.WithQueryString(), nil
		}).Live(changed),
		"counts": inertia.Lazy(func(ctx context.Context) (actions.InventoryCounts, error) {
			return actions.InventoryCountsOf(ctx, accountID)
		}).Live(changed),
		"filter": orAll(q.Filter), "q": q.Q,
	})
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[actions.InventoryItemQuery]()
	if err != nil {
		return web.Fail(err)
	}
	values, err := actions.InventoryItemPrefillOf(r, models.CurrentAccountID(r), q.Kind, q.From)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Inventory/Create", formProps(r, inertia.Props{"values": values}))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InventoryItemForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreInventoryItem(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVENTORY_ITEM_CREATED")
	return web.RedirectRoute("inventory-items.show", "inventory_item", id)
}

func Show(r *web.Request) *web.Response {
	item, err := actions.FromRoute[models.InventoryItem](r)
	if err != nil {
		return web.Fail(err)
	}
	detail, err := actions.InventoryItemDetailOf(r, models.CurrentAccountID(r), item.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Inventory/Show", inertia.Props{"item": inertia.Live(detail, events.AccountChanged{AccountID: models.CurrentAccountID(r)})})
}

func Edit(r *web.Request) *web.Response {
	item, err := actions.FromRoute[models.InventoryItem](r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Inventory/Edit", formProps(r, inertia.Props{"item": item}))
}

func Update(r *web.Request) *web.Response {
	item, err := actions.FromRoute[models.InventoryItem](r)
	if err != nil {
		return web.Fail(err)
	}
	var form actions.InventoryItemChanges
	if err := r.ValidateInto(&form, form.RulesFor(item)...); err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateInventoryItem(r, models.CurrentAccountID(r), item.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVENTORY_ITEM_SAVED")
	return web.RedirectRoute("inventory-items.show", &item)
}

func Destroy(r *web.Request) *web.Response {
	item, err := actions.FromRoute[models.InventoryItem](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteInventoryItem(r, models.CurrentAccountID(r), item.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVENTORY_ITEM_DELETED")
	return web.RedirectRoute("inventory-items.index")
}

func orAll(f models.InventoryFilter) models.InventoryFilter {
	if f == "" {
		return models.InventoryFilterAll
	}
	return f
}

func formProps(r *web.Request, props inertia.Props) inertia.Props {
	props["currencies"], props["articleNumberTypes"] = actions.CurrencyOptions(r), models.ArticleNumberTypes
	props["suggestFors"], props["supplyTypes"] = models.InventorySuggestFors, models.SupplyTypes
	return props
}
