package inventorymoves

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.InventoryMoveListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.InventoryMovesOf(r, models.CurrentAccountID(r), q, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString())
}

func Show(r *web.Request) *web.Response {
	m, err := actions.FromRoute[models.InventoryMove](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m)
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
	id, err := actions.StoreInventoryMove(r, models.CurrentAccountID(r), item.ID, form)
	if err != nil {
		return web.Fail(err)
	}
	return move(r, id, http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	var form actions.InventoryMoveForm
	if err := r.ValidateInto(&form, form.ChangeRules()...); err != nil {
		return web.Fail(err)
	}
	m, err := actions.FromRoute[models.InventoryMove](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ChangeInventoryMove(r, models.CurrentAccountID(r), m.ID, form); err != nil {
		return web.Fail(err)
	}
	return move(r, m.ID, http.StatusOK)
}

func Destroy(r *web.Request) *web.Response {
	m, err := actions.FromRoute[models.InventoryMove](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteInventoryMove(r, models.CurrentAccountID(r), m.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func move(r *web.Request, id int64, status int) *web.Response {
	m, err := actions.Find[models.InventoryMove](r, models.CurrentAccountID(r), id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m).WithStatus(status)
}
