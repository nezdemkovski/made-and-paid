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

func apiExpenseRoutes(read, write *routing.Router) {
	accountant := write.Middleware(accountaccess.Can{Section: models.SectionExpenses, AccountantWrites: true})
	accountant.Post("/bulk-expenses", bulkexpenses.Store).Name("bulk-expenses.store")
	accountant.Post("/expenses/{expense}/lock", lockedexpenses.Store).Name("locked-expenses.store")
	accountant.Delete("/expenses/{expense}/lock", lockedexpenses.Destroy).Name("locked-expenses.destroy")

	section := accountaccess.Can{Section: models.SectionExpenses}
	read, write = read.Middleware(section), write.Middleware(section)

	read.Resource("expenses", routing.Resource{Index: expenses.Index, Create: expenses.Create, Show: expenses.Show})
	write.Limits(documentLimits).Resource("expenses", routing.Resource{Store: expenses.Store, Update: expenses.Update, Destroy: expenses.Destroy})
	read.Get("/expenses/{expense}/isdoc", expenseisdocs.Show).Name("expense-isdocs.show")
	write.Prefix("/expenses/{expense}").Name("expense-").Resource("payments", routing.Resource{Store: expensepayments.Store, Destroy: expensepayments.Destroy})
	write.Post("/expenses/{expense}/attachments", expenseattachments.Store).Limits(web.Limits{Uploads: uploadLimit}).Name("expense-attachments.store")
	read.Get("/expenses/{expense}/attachments/{file}", expenseattachments.Show).Name("expense-attachments.show")
	write.Delete("/expenses/{expense}/attachments/{file}", expenseattachments.Destroy).Name("expense-attachments.destroy")

	write.Delete("/inbox", inbox.Destroy).Name("inbox.destroy")
	read.Prefix("/inbox").Name("inbox-").Resource("files", routing.Resource{Index: inboxfiles.Index, Show: inboxfiles.Show})
	write.Post("/inbox/files", inboxfiles.Store).Limits(web.Limits{Body: apiInboxBodyLimit, Uploads: uploadLimit}).Name("inbox-files.store")
	write.Prefix("/inbox").Name("inbox-").Resource("files", routing.Resource{Update: inboxfiles.Update, Destroy: inboxfiles.Destroy})
	write.Post("/inbox/files/{file}/attachment", inboxattachments.Store).Name("inbox-attachments.store")
}
