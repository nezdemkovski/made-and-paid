package publicinvoices

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	i, err := actions.InvoiceByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MarkInvoiceViewed(r, i, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	page, err := actions.PublicInvoiceOf(r, i)
	if err != nil {
		return web.Fail(err)
	}
	formats, err := actions.InvoiceExportFormats(r, i)
	if err != nil {
		return web.Fail(err)
	}
	capabilities := actions.CapabilitiesFor(actions.ValueOr(i.Supplier.V.Country, ""))
	return inertia.Render("PublicInvoices/Show", inertia.Props{
		"invoice": page.Invoice, "otherInvoices": page.OtherInvoices, "history": page.History,
		"issuerCapabilities": capabilities, "exportFormats": formats,
		"paymentCode": page.PaymentCode, "attachments": page.Attachments,
	})
}
