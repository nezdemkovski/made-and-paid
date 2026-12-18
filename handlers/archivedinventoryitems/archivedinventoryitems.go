package archivedinventoryitems

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	return archive(r, true, "INVENTORY_ITEM_ARCHIVED")
}

func Destroy(r *web.Request) *web.Response {
	return archive(r, false, "INVENTORY_ITEM_UNARCHIVED")
}

func archive(r *web.Request, archived bool, code string) *web.Response {
	item, err := actions.FromRoute[models.InventoryItem](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ArchiveInventoryItem(r, models.CurrentAccountID(r), item.ID, archived); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, code)
	return web.Back()
}
