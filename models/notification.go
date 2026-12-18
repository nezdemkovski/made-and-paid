package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type NotificationCategory string

const (
	NotificationsUnpairedPayments NotificationCategory = "unpaired_payments"
	NotificationsReminders        NotificationCategory = "reminders"
	NotificationsOthers           NotificationCategory = "others"
)

type NotificationGroup string

const (
	NotifyUnpairedPaymentsIncoming NotificationGroup = "unpaired_payments_incoming"
	NotifyUnpairedPaymentsOutgoing NotificationGroup = "unpaired_payments_outgoing"
	NotifyExpenseDueDateReminder   NotificationGroup = "expense_due_date_reminder"
	NotifyDealNextStepsDueToday    NotificationGroup = "deal_next_steps_due_today"
	NotifyInvoiceOverdue           NotificationGroup = "invoice_overdue"
	NotifyInsufficientInventory    NotificationGroup = "insufficient_inventory"
	NotifyVatTurnover              NotificationGroup = "vat_turnover"
	NotifyEmails                   NotificationGroup = "emails"
	NotifySubjects                 NotificationGroup = "subjects"
	NotifyIntegrations             NotificationGroup = "integrations"
	NotifyInvoiceGenerators        NotificationGroup = "invoice_generators"
	NotifyExpenseGenerators        NotificationGroup = "expense_generators"
	NotifyInbox                    NotificationGroup = "inbox"
)

var NotificationGroups = []NotificationGroup{
	NotifyUnpairedPaymentsIncoming, NotifyUnpairedPaymentsOutgoing, NotifyExpenseDueDateReminder, NotifyDealNextStepsDueToday,
	NotifyInvoiceOverdue, NotifyInsufficientInventory, NotifyVatTurnover, NotifyEmails, NotifySubjects, NotifyIntegrations,
	NotifyInvoiceGenerators, NotifyExpenseGenerators, NotifyInbox,
}

var NotificationCategoryGroups = []struct {
	Category NotificationCategory
	Groups   []NotificationGroup
}{
	{NotificationsUnpairedPayments, []NotificationGroup{NotifyUnpairedPaymentsIncoming, NotifyUnpairedPaymentsOutgoing}},
	{NotificationsReminders, []NotificationGroup{NotifyExpenseDueDateReminder, NotifyDealNextStepsDueToday, NotifyInvoiceOverdue, NotifyInsufficientInventory}},
	{NotificationsOthers, []NotificationGroup{
		NotifyVatTurnover, NotifyEmails, NotifySubjects, NotifyIntegrations, NotifyInvoiceGenerators, NotifyExpenseGenerators, NotifyInbox,
	}},
}

type NotificationSetting struct {
	model.Model

	ID           int64                        `json:"-"`
	AccountID    int64                        `json:"-"`
	MembershipID int64                        `json:"-"`
	EmailGroups  db.JSON[[]NotificationGroup] `json:"email_groups"`
	LastDigestOn *date.Date                   `json:"-"`
	CreatedAt    time.Time                    `json:"-"`
	UpdatedAt    time.Time                    `json:"-"`
}
