package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accountaccess"
	"app/handlers/bulkexpenses"
	"app/handlers/expenseattachments"
	"app/handlers/expensegeneratorexports"
	"app/handlers/expensegenerators"
	"app/handlers/expenseisdocs"
	"app/handlers/expensepayments"
	"app/handlers/expenses"
	"app/handlers/expensetags"
	"app/handlers/inbox"
	"app/handlers/inboxarchives"
	"app/handlers/inboxattachments"
	"app/handlers/inboxfiles"
	"app/handlers/lockedexpenses"
	"app/handlers/paidexpenses"
	"app/handlers/pausedexpensegenerators"
	"app/handlers/recurringexpenses"
	"app/handlers/trashedexpenses"
	"app/models"
)

func expenseBulkRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionExpenses, AccountantWrites: true}).Group(func(route *routing.Router) {
		route.Post("/bulk-expenses", bulkexpenses.Store).Name("bulk-expenses.store")
		route.Post("/expenses/{expense}/lock", lockedexpenses.Store).Name("locked-expenses.store")
		route.Delete("/expenses/{expense}/lock", lockedexpenses.Destroy).Name("locked-expenses.destroy")
	})
}

func expenseRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionExpenses, ReadOnly: true}).Group(func(route *routing.Router) {
		route.Limits(documentLimits).Post("/expenses/create", expenses.Create).Name("expenses.create-preview")
		route.Limits(documentLimits).Post("/expenses/{expense}/edit", expenses.Edit).Name("expenses.edit-preview")
		route.Limits(documentLimits).Post("/expense-generators/create", expensegenerators.Create).Name("expense-generators.create-preview")
		route.Limits(documentLimits).Post("/expense-generators/{expense_generator}/edit", expensegenerators.Edit).Name("expense-generators.edit-preview")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionExpenses}).Group(func(route *routing.Router) {
		route.Limits(documentLimits).Resource("expenses", routing.Resource{
			Index:   expenses.Index,
			Create:  expenses.Create,
			Store:   expenses.Store,
			Show:    expenses.Show,
			Edit:    expenses.Edit,
			Update:  expenses.Update,
			Destroy: expenses.Destroy,
		})

		route.Prefix("/expenses/{expense}").Name("expense-").Resource("payments", routing.Resource{
			Store:   expensepayments.Store,
			Destroy: expensepayments.Destroy,
		})
		route.Post("/expenses/{expense}/paid", paidexpenses.Store).Name("paid-expenses.store")
		route.Delete("/expenses/{expense}/paid", paidexpenses.Destroy).Name("paid-expenses.destroy")
		route.Post("/expenses/{expense}/attachments", expenseattachments.Store).Limits(web.Limits{Uploads: uploadLimit}).Name("expense-attachments.store")
		route.Delete("/expenses/{expense}/attachments/{file}", expenseattachments.Destroy).Name("expense-attachments.destroy")
		route.Put("/expenses/{expense}/tags", expensetags.Update).Name("expense-tags.update")
		route.Get("/expenses/{expense}/isdoc", expenseisdocs.Show).Name("expense-isdocs.show")

		route.Resource("trashed-expenses", routing.Resource{
			Index:     trashedexpenses.Index,
			Update:    trashedexpenses.Update,
			Destroy:   trashedexpenses.Destroy,
			Parameter: "expense",
		})

		route.Get("/expense-generators/export", expensegeneratorexports.Show).Name("expense-generator-exports.show")
		route.Limits(documentLimits).Resource("expense-generators", routing.Resource{
			Index:   expensegenerators.Index,
			Create:  expensegenerators.Create,
			Store:   expensegenerators.Store,
			Show:    expensegenerators.Show,
			Edit:    expensegenerators.Edit,
			Update:  expensegenerators.Update,
			Destroy: expensegenerators.Destroy,
		})
		route.Post("/expense-generators/{expense_generator}/pause", pausedexpensegenerators.Store).Name("paused-expense-generators.store")
		route.Delete("/expense-generators/{expense_generator}/pause", pausedexpensegenerators.Destroy).Name("paused-expense-generators.destroy")
		route.Delete("/recurring-expenses", recurringexpenses.Destroy).Name("recurring-expenses.destroy")

		route.Singleton("inbox", routing.Singleton{
			Show:    inbox.Show,
			Destroy: inbox.Destroy,
		})
		route.Get("/inbox/archive", inboxarchives.Show).Name("inbox-archive.show")
		route.Prefix("/inbox").Name("inbox-").Resource("files", routing.Resource{
			Store:   inboxfiles.Store,
			Show:    inboxfiles.Show,
			Update:  inboxfiles.Update,
			Destroy: inboxfiles.Destroy,
		})
		route.Post("/inbox/files/{file}/attachment", inboxattachments.Store).Name("inbox-attachments.store")

		bankRoutes(route)
	})
}
