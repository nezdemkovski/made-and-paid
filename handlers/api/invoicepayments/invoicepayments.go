package invoicepayments

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiresponse"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InvoicePaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RecordInvoicePayment(r, models.CurrentAccountID(r), invoice.ID, form); err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, invoice.ID, http.StatusCreated, actions.InvoiceDetailOf)
}

func Destroy(r *web.Request) *web.Response {
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	payment, err := actions.ChildFromRoute[models.InvoicePayment](r, "invoice_id", invoice.ID, "payment")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RemoveInvoicePayment(r, models.CurrentAccountID(r), invoice.ID, payment.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
