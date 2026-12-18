package inventorystocktakes

import (
	"bytes"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/spreadsheet"
)

type StocktakeQuery struct {
	Date *date.Date `json:"date"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[StocktakeQuery]()
	if err != nil {
		return web.Fail(err)
	}
	on := models.Today(r)
	if q.Date != nil {
		on = *q.Date
	}
	file, err := actions.InventoryStocktake(r, models.CurrentAccountID(r), on)
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(file.Name, bytes.NewReader(file.Data)).WithHeader("Content-Type", spreadsheet.XLSXType)
}
