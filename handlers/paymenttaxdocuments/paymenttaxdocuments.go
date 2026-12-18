package paymenttaxdocuments

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	payment, err := actions.ChildFromRoute[models.InvoicePayment](r, "invoice_id", invoice.ID, "payment")
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.IssuePaymentTaxDocument(r, models.CurrentAccountID(r), invoice.ID, payment.ID)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INVOICE_CREATED")
	return web.RedirectRoute("invoices.show", "invoice", id)
}
