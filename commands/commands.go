package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&CreateOwner{},
	&SendEmailReminders{},
	&IssueRecurringInvoices{},
	&CreateRecurringExpenses{},
	&SendNotificationDigests{},
	&SendMonthlySummaries{},
	&RefreshAres{},
	&ScanTodos{},
	&SendEetSales{},
}
