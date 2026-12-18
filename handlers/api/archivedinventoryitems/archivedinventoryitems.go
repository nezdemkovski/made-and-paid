package archivedinventoryitems

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiresponse"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return archive(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return archive(r, false)
}

func archive(r *web.Request, archived bool) *web.Response {
	item, err := actions.FromRoute[models.InventoryItem](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ArchiveInventoryItem(r, models.CurrentAccountID(r), item.ID, archived); err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, item.ID, http.StatusOK, actions.InventoryItemDetailOf)
}
