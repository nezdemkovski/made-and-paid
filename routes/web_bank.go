package routes

import (
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/bankoverview"
	"app/handlers/cashregisters"
	"app/handlers/dismissedmovements"
	"app/handlers/eetsales"
	"app/handlers/ledgeraccounts"
	"app/handlers/ledgerexports"
	"app/handlers/movementpairings"
	"app/handlers/movements"
	"app/handlers/statementpreviews"
	"app/handlers/statements"
	"app/handlers/unpairedmovements"
)

func bankRoutes(route *routing.Router) {
	route.Get("/bank", bankoverview.Show).Name("bank-overview.show")
	bank := route.Prefix("/bank")
	bank.Name("ledger-").Resource("accounts", routing.Resource{
		Index:     ledgeraccounts.Index,
		Show:      ledgeraccounts.Show,
		Update:    ledgeraccounts.Update,
		Parameter: "bank_account",
	})
	route.Get("/bank/accounts/{bank_account}/export", ledgerexports.Show).Name("ledger-exports.show")
	route.Post("/bank/accounts/{bank_account}/movements", movements.Store).Name("movements.store")
	route.Post("/bank/accounts/{bank_account}/statements", statements.Store).Name("statements.store")
	route.Post("/bank/accounts/{bank_account}/statement-previews", statementpreviews.Store).Name("statement-previews.store")
	bank.Resource("cash-registers", routing.Resource{
		Store:     cashregisters.Store,
		Destroy:   cashregisters.Destroy,
		Parameter: "bank_account",
	})
	bank.Resource("movements", routing.Resource{
		Show:    movements.Show,
		Update:  movements.Update,
		Destroy: movements.Destroy,
	})
	route.Post("/bank/movements/{movement}/pairing", movementpairings.Store).Name("movement-pairings.store")
	route.Post("/bank/movements/{movement}/dismissal", dismissedmovements.Store).Name("dismissed-movements.store")
	route.Get("/bank/unpaired", unpairedmovements.Index).Name("unpaired-movements.index")
	route.Get("/bank/eet-sales", eetsales.Index).Middleware(accountaccess.EET).Name("eet-sales.index")
}
