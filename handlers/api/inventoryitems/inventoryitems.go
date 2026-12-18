package inventoryitems

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiresponse"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.InventoryItemListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.InventoryItemsOf(r, models.CurrentAccountID(r), q, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString())
}

func Show(r *web.Request) *web.Response {
	item, err := actions.FromRoute[models.InventoryItem](r)
	if err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, item.ID, http.StatusOK, actions.InventoryItemDetailOf)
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
	return apiresponse.Detail(r, id, http.StatusCreated, actions.InventoryItemDetailOf)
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
	return apiresponse.Detail(r, item.ID, http.StatusOK, actions.InventoryItemDetailOf)
}

func Destroy(r *web.Request) *web.Response {
	item, err := actions.FromRoute[models.InventoryItem](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteInventoryItem(r, models.CurrentAccountID(r), item.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
