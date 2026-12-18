package expenseisdocs

import (
	"bytes"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	e, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	data, name, err := actions.ExpenseIsdoc(r, e)
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(name, bytes.NewReader(data)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}
