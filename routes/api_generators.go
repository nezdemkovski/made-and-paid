package routes

import (
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/api/expensegenerators"
	"app/handlers/api/generatorduplicates"
	"app/handlers/api/generatorinvoices"
	"app/handlers/api/generators"
	"app/handlers/api/pausedgenerators"
	"app/models"
)

func apiGeneratorRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionInvoices}).Group(func(route *routing.Router) {
		route.Get("/generators", generators.Index).Name("api.generators.index")
		route.Limits(documentLimits).Post("/generators", generators.Store).Name("api.generators.store")
		route.Get("/generators/{generator}", generators.Show).Name("api.generators.show")
		route.Limits(documentLimits).Patch("/generators/{generator}", generators.Update).Name("api.generators.update")
		route.Delete("/generators/{generator}", generators.Destroy).Name("api.generators.destroy")
		route.Post("/generators/{generator}/duplicates", generatorduplicates.Store).Name("api.generator-duplicates.store")
		route.Post("/generators/{generator}/pause", pausedgenerators.Store).Name("api.paused-generators.store")
		route.Delete("/generators/{generator}/pause", pausedgenerators.Destroy).Name("api.paused-generators.destroy")
		route.Post("/generators/{generator}/invoices", generatorinvoices.Store).Name("api.generator-invoices.store")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionExpenses}).Group(func(route *routing.Router) {
		route.Get("/expense-generators", expensegenerators.Index).Name("api.expense-generators.index")
		route.Limits(documentLimits).Post("/expense-generators", expensegenerators.Store).Name("api.expense-generators.store")
		route.Get("/expense-generators/{expense_generator}", expensegenerators.Show).Name("api.expense-generators.show")
		route.Limits(documentLimits).Patch("/expense-generators/{expense_generator}", expensegenerators.Update).Name("api.expense-generators.update")
		route.Delete("/expense-generators/{expense_generator}", expensegenerators.Destroy).Name("api.expense-generators.destroy")
	})
}
