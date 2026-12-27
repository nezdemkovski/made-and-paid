package routes

import (
	"go.laravel.com/auth"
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
		route.Post("/bulk-expenses", bulkexpenses.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.bulk-expenses.store")
		route.Post("/expenses/{expense}/lock", lockedexpenses.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.locked-expenses.store")
		route.Delete("/expenses/{expense}/lock", lockedexpenses.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.locked-expenses.destroy")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionExpenses}).Group(func(route *routing.Router) {
		route.Get("/expenses/{expense}/isdoc", expenseisdocs.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.expense-isdocs.show")
		route.Get("/expenses", expenses.Index).Middleware(auth.RequireScopes(models.APIRead)).Name("api.expenses.index")
		route.Get("/expenses/create", expenses.Create).Middleware(auth.RequireScopes(models.APIRead)).Name("api.expenses.create")
		route.Limits(documentLimits).Post("/expenses", expenses.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.expenses.store")
		route.Get("/expenses/{expense}", expenses.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.expenses.show")
		route.Limits(documentLimits).Patch("/expenses/{expense}", expenses.Update).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.expenses.update")
		route.Delete("/expenses/{expense}", expenses.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.expenses.destroy")
		route.Post("/expenses/{expense}/payments", expensepayments.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.expense-payments.store")
		route.Delete("/expenses/{expense}/payments/{payment}", expensepayments.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.expense-payments.destroy")
		route.Post("/expenses/{expense}/attachments", expenseattachments.Store).Limits(web.Limits{Uploads: uploadLimit}).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.expense-attachments.store")
		route.Get("/expenses/{expense}/attachments/{file}", expenseattachments.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.expense-attachments.show")
		route.Delete("/expenses/{expense}/attachments/{file}", expenseattachments.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.expense-attachments.destroy")

		route.Delete("/inbox", inbox.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inbox.destroy")
		route.Get("/inbox/files", inboxfiles.Index).Middleware(auth.RequireScopes(models.APIRead)).Name("api.inbox-files.index")
		route.Post("/inbox/files", inboxfiles.Store).Limits(web.Limits{Body: apiInboxBodyLimit, Uploads: uploadLimit}).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inbox-files.store")
		route.Get("/inbox/files/{file}", inboxfiles.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.inbox-files.show")
		route.Patch("/inbox/files/{file}", inboxfiles.Update).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inbox-files.update")
		route.Delete("/inbox/files/{file}", inboxfiles.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inbox-files.destroy")
		route.Post("/inbox/files/{file}/attachment", inboxattachments.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inbox-attachments.store")
	})
}
