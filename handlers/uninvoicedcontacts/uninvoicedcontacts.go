package uninvoicedcontacts

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ViewSection(models.SectionInvoices)); err != nil {
		return web.Fail(err)
	}
	contacts, err := actions.LatelyUninvoicedContactsOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("UninvoicedContacts/Index", inertia.Props{"contacts": contacts})
}
