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

func apiGeneratorRoutes(read, write *routing.Router) {
	invoices := accountaccess.Can{Section: models.SectionInvoices}
	read.Middleware(invoices).Resource("generators", routing.Resource{Index: generators.Index, Show: generators.Show})
	onInvoices := write.Middleware(invoices)
	onInvoices.Limits(documentLimits).Resource("generators", routing.Resource{Store: generators.Store, Update: generators.Update, Destroy: generators.Destroy})
	onInvoices.Post("/generators/{generator}/duplicates", generatorduplicates.Store).Name("generator-duplicates.store")
	onInvoices.Post("/generators/{generator}/pause", pausedgenerators.Store).Name("paused-generators.store")
	onInvoices.Delete("/generators/{generator}/pause", pausedgenerators.Destroy).Name("paused-generators.destroy")
	onInvoices.Post("/generators/{generator}/invoices", generatorinvoices.Store).Name("generator-invoices.store")

	expenses := accountaccess.Can{Section: models.SectionExpenses}
	read.Middleware(expenses).Resource("expense-generators", routing.Resource{Index: expensegenerators.Index, Show: expensegenerators.Show})
	write.Middleware(expenses).Limits(documentLimits).Resource("expense-generators", routing.Resource{Store: expensegenerators.Store, Update: expensegenerators.Update, Destroy: expensegenerators.Destroy})
}
