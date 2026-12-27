package invoicepayments

import (
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InvoicePaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !form.PaidOn.Present {
		return web.Invalid("paid_on", lang.Get(r, "validation.payment_date_required"))
	}
	if !form.Amount.Present {
		return web.Invalid("amount", lang.Get(r, "validation.payment_amount_required"))
	}
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RecordInvoicePayment(r, models.CurrentAccountID(r), invoice.ID, form); err != nil {
		return web.Fail(err)
	}
	params := map[string]any{"amount": form.Amount.Value, "paid_on": form.PaidOn.Value}
	if form.SendThankYou != nil && *form.SendThankYou {
		params["thank_you"] = true
	}
	toast.FlashWith(r, "PAYMENT_RECORDED", params)
	return web.RedirectRoute("invoices.show", &invoice)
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
	toast.Flash(r, "PAYMENT_REMOVED")
	return web.RedirectRoute("invoices.show", &invoice)
}
