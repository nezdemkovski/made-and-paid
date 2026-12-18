package routes

import (
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/contactexports"
	"app/handlers/contactimports"
	"app/handlers/contactmerges"
	"app/handlers/contactoverview"
	"app/handlers/contacts"
	"app/handlers/contactvcards"
	"app/handlers/uninvoicedcontacts"
	"app/models"
)

func contactRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionContacts}).Group(func(route *routing.Router) {
		route.Get("/contacts/overview", contactoverview.Index).Name("contact-overview.index")
		route.Get("/contacts/lately-uninvoiced", uninvoicedcontacts.Index).Name("uninvoiced-contacts.index")
		route.Get("/contacts/export", contactexports.Index).Name("contact-exports.index")
		route.Resource("contacts", routing.Resource{
			Index:   contacts.Index,
			Create:  contacts.Create,
			Show:    contacts.Show,
			Edit:    contacts.Edit,
			Destroy: contacts.Destroy,
		})
		route.Precognitive().Resource("contacts", routing.Resource{
			Store:  contacts.Store,
			Update: contacts.Update,
		})
		route.Get("/contacts/{contact}/vcard", contactvcards.Show).Name("contact-vcards.show")
		route.Post("/contacts/{contact}/merges", contactmerges.Store).Name("contact-merges.store")
		route.Get("/contact-exports/{format}", contactexports.Show).Name("contact-exports.show")
		route.Get("/contact-imports/create", contactimports.Create).Name("contact-imports.create")
		route.Post("/contact-imports", contactimports.Store).Name("contact-imports.store")
	})
}
