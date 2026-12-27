package invoices

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiresponse"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.InvoiceListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.InvoicePageOf(r, q, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString())
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[actions.InvoicePrefillQuery]()
	if err != nil {
		return web.Fail(err)
	}
	p, err := actions.InvoicePrefillOf(r, models.CurrentAccountID(r), q)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(p)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.InvoiceForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreInvoice(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, id, web.Created, actions.InvoiceDetailOf)
}

func Show(r *web.Request) *web.Response {
	return apiresponse.Show(r, "invoice", actions.InvoiceDetailFrom)
}

func Update(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	var form actions.InvoiceForm
	if err := r.ValidateInto(&form, form.ChangeRules()...); err != nil {
		return web.Fail(err)
	}
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ChangeInvoice(r, accountID, invoice.ID, form); err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, invoice.ID, web.JSON, actions.InvoiceDetailOf)
}

func Destroy(r *web.Request) *web.Response {
	invoice, err := actions.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TrashInvoice(r, models.CurrentAccountID(r), invoice.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
