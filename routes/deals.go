package routes

import (
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/completeddealsteps"
	"app/handlers/dealboard"
	"app/handlers/dealclosures"
	"app/handlers/dealflows"
	"app/handlers/dealnextsteps"
	"app/handlers/dealnotes"
	"app/handlers/deals"
	"app/handlers/dealstages"
	"app/models"
)

func dealRoutes(route *routing.Router) {
	route.Prefix("/settings").Middleware(accountaccess.Can{Section: models.SectionSettings}).Group(func(route *routing.Router) {
		route.Resource("deal-flows", routing.Resource{
			Index:   dealflows.Index,
			Create:  dealflows.Create,
			Store:   dealflows.Store,
			Edit:    dealflows.Edit,
			Update:  dealflows.Update,
			Destroy: dealflows.Destroy,
		})
	})
	route.Middleware(accountaccess.Can{Section: models.SectionContacts}).Group(func(route *routing.Router) {
		onDeal := route.Prefix("/deals/{deal}").Name("deal-")
		route.Get("/deal-board", dealboard.Show).Name("deal-board.show")
		route.Get("/deal-next-steps", dealnextsteps.Index).Name("deal-next-steps.index")
		route.Resource("deals", routing.Resource{
			Index:   deals.Index,
			Create:  deals.Create,
			Store:   deals.Store,
			Show:    deals.Show,
			Edit:    deals.Edit,
			Update:  deals.Update,
			Destroy: deals.Destroy,
		})
		route.Put("/deals/{deal}/stage", dealstages.Update).Name("deal-stages.update")
		route.Post("/deals/{deal}/closure", dealclosures.Store).Name("deal-closures.store")
		route.Delete("/deals/{deal}/closure", dealclosures.Destroy).Name("deal-closures.destroy")
		onDeal.Resource("next-steps", routing.Resource{
			Store:     dealnextsteps.Store,
			Update:    dealnextsteps.Update,
			Destroy:   dealnextsteps.Destroy,
			Parameter: "step",
		})
		route.Post("/deals/{deal}/next-steps/{step}/completion", completeddealsteps.Store).Name("completed-deal-steps.store")
		route.Delete("/deals/{deal}/next-steps/{step}/completion", completeddealsteps.Destroy).Name("completed-deal-steps.destroy")
		onDeal.Resource("notes", routing.Resource{
			Store:   dealnotes.Store,
			Update:  dealnotes.Update,
			Destroy: dealnotes.Destroy,
		})
	})
}
