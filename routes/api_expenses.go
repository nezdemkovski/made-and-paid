package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accountaccess"
	"app/handlers/api/bulkexpenses"
	"app/handlers/api/expenseattachments"
	"app/handlers/api/expensepayments"
	"app/handlers/api/expenses"
	"app/handlers/api/inbox"
	"app/handlers/api/inboxattachments"
	"app/handlers/api/inboxfiles"
	"app/handlers/api/lockedexpenses"
	"app/handlers/expenseisdocs"
	"app/models"
)

const apiInboxBodyLimit = 6 << 20

func apiExpenseRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionExpenses, AccountantWrites: true}).Group(func(route *routing.Router) {
		route.Post("/bulk-expenses", bulkexpenses.Store).Name("api.bulk-expenses.store")
		route.Post("/expenses/{expense}/lock", lockedexpenses.Store).Name("api.locked-expenses.store")
		route.Delete("/expenses/{expense}/lock", lockedexpenses.Destroy).Name("api.locked-expenses.destroy")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionExpenses}).Group(func(route *routing.Router) {
		route.Get("/expenses/{expense}/isdoc", expenseisdocs.Show).Name("api.expense-isdocs.show")
		route.Get("/expenses", expenses.Index).Name("api.expenses.index")
		route.Get("/expenses/create", expenses.Create).Name("api.expenses.create")
		route.Limits(documentLimits).Post("/expenses", expenses.Store).Name("api.expenses.store")
		route.Get("/expenses/{expense}", expenses.Show).Name("api.expenses.show")
		route.Limits(documentLimits).Patch("/expenses/{expense}", expenses.Update).Name("api.expenses.update")
		route.Delete("/expenses/{expense}", expenses.Destroy).Name("api.expenses.destroy")
		route.Post("/expenses/{expense}/payments", expensepayments.Store).Name("api.expense-payments.store")
		route.Delete("/expenses/{expense}/payments/{payment}", expensepayments.Destroy).Name("api.expense-payments.destroy")
		route.Post("/expenses/{expense}/attachments", expenseattachments.Store).Limits(web.Limits{Uploads: uploadLimit}).Name("api.expense-attachments.store")
		route.Get("/expenses/{expense}/attachments/{file}", expenseattachments.Show).Name("api.expense-attachments.show")
		route.Delete("/expenses/{expense}/attachments/{file}", expenseattachments.Destroy).Name("api.expense-attachments.destroy")

		route.Delete("/inbox", inbox.Destroy).Name("api.inbox.destroy")
		route.Get("/inbox/files", inboxfiles.Index).Name("api.inbox-files.index")
		route.Post("/inbox/files", inboxfiles.Store).Limits(web.Limits{Body: apiInboxBodyLimit, Uploads: uploadLimit}).Name("api.inbox-files.store")
		route.Get("/inbox/files/{file}", inboxfiles.Show).Name("api.inbox-files.show")
		route.Patch("/inbox/files/{file}", inboxfiles.Update).Name("api.inbox-files.update")
		route.Delete("/inbox/files/{file}", inboxfiles.Destroy).Name("api.inbox-files.destroy")
		route.Post("/inbox/files/{file}/attachment", inboxattachments.Store).Name("api.inbox-attachments.store")
	})
}
