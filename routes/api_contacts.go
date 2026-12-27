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

func apiContactRoutes(read, write *routing.Router) {
	settings := read.Middleware(accountaccess.Can{Section: models.SectionSettings})
	settings.Get("/bank-accounts", bankaccounts.Index).Name("bank-accounts.index")
	settings.Get("/number-series", numberseries.Index).Name("number-series.index")

	read.Middleware(accountaccess.Can{Section: models.SectionExpenses}).Prefix("/bank").Name("ledger-").Resource("accounts", routing.Resource{Index: ledgeraccounts.Index, Show: ledgeraccounts.Show, Parameter: "bank_account"})

	section := accountaccess.Can{Section: models.SectionContacts}
	read.Middleware(section).Resource("contacts", routing.Resource{Index: contacts.Index, Show: contacts.Show})
	write.Middleware(section).Resource("contacts", routing.Resource{Store: contacts.Store, Update: contacts.Update, Destroy: contacts.Destroy})
}
