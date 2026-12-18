package expensegeneratorexports

import (
	"bytes"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/spreadsheet"
)

func Show(r *web.Request) *web.Response {
	data, name, err := actions.ExpenseGeneratorsSheet(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(name, bytes.NewReader(data)).WithHeader("Content-Type", spreadsheet.XLSXType)
}
