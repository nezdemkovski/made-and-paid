package invoiceemails

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.EmailForm]()
	if err != nil {
		return web.Fail(err)
	}
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	m, err := actions.SendInvoiceEmail(r, models.CurrentAccountID(r), invoice.ID, form)
	if err != nil {
		return web.Fail(err)
	}
	code, params := m.SentToast()
	toast.FlashWith(r, code, params)
	return web.RedirectRoute("invoices.show", &invoice)
}
