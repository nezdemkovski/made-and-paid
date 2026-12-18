package invoiceemails

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.MessageForm]()
	if err != nil {
		return web.Fail(err)
	}
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	m, err := actions.SendInvoiceMessage(r, models.CurrentAccountID(r), invoice.ID, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m).WithStatus(http.StatusCreated)
}
