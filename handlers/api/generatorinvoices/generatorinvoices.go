package generatorinvoices

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	generator, err := actions.FromRoute[models.Generator](r)
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.IssueFromGenerator(r, accountID, generator.ID)
	if err != nil {
		return web.Fail(err)
	}
	invoice, err := actions.InvoiceDetailOf(r, accountID, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(invoice).WithStatus(http.StatusCreated)
}
