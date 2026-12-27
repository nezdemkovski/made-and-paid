package routes

import (
	"go.laravel.com/auth"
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
		route.Get("/generators", generators.Index).Middleware(auth.RequireScopes(models.APIRead)).Name("api.generators.index")
		route.Limits(documentLimits).Post("/generators", generators.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.generators.store")
		route.Get("/generators/{generator}", generators.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.generators.show")
		route.Limits(documentLimits).Patch("/generators/{generator}", generators.Update).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.generators.update")
		route.Delete("/generators/{generator}", generators.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.generators.destroy")
		route.Post("/generators/{generator}/duplicates", generatorduplicates.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.generator-duplicates.store")
		route.Post("/generators/{generator}/pause", pausedgenerators.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.paused-generators.store")
		route.Delete("/generators/{generator}/pause", pausedgenerators.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.paused-generators.destroy")
		route.Post("/generators/{generator}/invoices", generatorinvoices.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.generator-invoices.store")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionExpenses}).Group(func(route *routing.Router) {
		route.Get("/expense-generators", expensegenerators.Index).Middleware(auth.RequireScopes(models.APIRead)).Name("api.expense-generators.index")
		route.Limits(documentLimits).Post("/expense-generators", expensegenerators.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.expense-generators.store")
		route.Get("/expense-generators/{expense_generator}", expensegenerators.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.expense-generators.show")
		route.Limits(documentLimits).Patch("/expense-generators/{expense_generator}", expensegenerators.Update).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.expense-generators.update")
		route.Delete("/expense-generators/{expense_generator}", expensegenerators.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.expense-generators.destroy")
	})
}
