package inventoryexports

import (
	"bytes"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ExportQuery struct {
	Filter actions.InventoryExportFilter `json:"filter"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[ExportQuery]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := actions.InventoryCSV(r, models.CurrentAccountID(r), q.Filter)
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(file.Name, bytes.NewReader(file.Data)).WithHeader("Content-Type", "text/csv; charset=utf-8")
}
