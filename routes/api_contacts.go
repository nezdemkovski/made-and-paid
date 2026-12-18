package routes

import (
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/api/bankaccounts"
	"app/handlers/api/contacts"
	"app/handlers/api/ledgeraccounts"
	"app/handlers/api/numberseries"
	"app/models"
)

func apiContactRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionSettings}).Group(func(route *routing.Router) {
		route.Get("/bank-accounts", bankaccounts.Index).Name("api.bank-accounts.index")
		route.Get("/number-series", numberseries.Index).Name("api.number-series.index")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionExpenses}).Group(func(route *routing.Router) {
		route.Get("/bank/accounts", ledgeraccounts.Index).Name("api.ledger-accounts.index")
		route.Get("/bank/accounts/{bank_account}", ledgeraccounts.Show).Name("api.ledger-accounts.show")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionContacts}).Group(func(route *routing.Router) {
		route.Get("/contacts", contacts.Index).Name("api.contacts.index")
		route.Post("/contacts", contacts.Store).Name("api.contacts.store")
		route.Get("/contacts/{contact}", contacts.Show).Name("api.contacts.show")
		route.Patch("/contacts/{contact}", contacts.Update).Name("api.contacts.update")
		route.Delete("/contacts/{contact}", contacts.Destroy).Name("api.contacts.destroy")
	})
}
