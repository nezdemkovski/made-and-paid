package models

import (
	"time"
	"uuid"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type WebhookEvent string

const (
	WebhookInvoiceCreated                   WebhookEvent = "invoice_created"
	WebhookInvoiceUpdated                   WebhookEvent = "invoice_updated"
	WebhookInvoiceRemoved                   WebhookEvent = "invoice_removed"
	WebhookInvoiceRestored                  WebhookEvent = "invoice_restored"
	WebhookInvoiceOverdue                   WebhookEvent = "invoice_overdue"
	WebhookInvoicePaid                      WebhookEvent = "invoice_paid"
	WebhookInvoicePaymentAdded              WebhookEvent = "invoice_payment_added"
	WebhookInvoicePaymentRemoved            WebhookEvent = "invoice_payment_removed"
	WebhookInvoiceSent                      WebhookEvent = "invoice_sent"
	WebhookInvoiceReminderSent              WebhookEvent = "invoice_reminder_sent"
	WebhookInvoiceLocked                    WebhookEvent = "invoice_locked"
	WebhookInvoiceUnlocked                  WebhookEvent = "invoice_unlocked"
	WebhookInvoiceCancelled                 WebhookEvent = "invoice_cancelled"
	WebhookInvoiceCancellationRemoved       WebhookEvent = "invoice_cancellation_removed"
	WebhookInvoiceUncollectible             WebhookEvent = "invoice_uncollectible"
	WebhookInvoiceUncollectibleRemoved      WebhookEvent = "invoice_uncollectible_removed"
	WebhookGeneratorCreated                 WebhookEvent = "generator_created"
	WebhookGeneratorUpdated                 WebhookEvent = "generator_updated"
	WebhookGeneratorRemoved                 WebhookEvent = "generator_removed"
	WebhookRecurringGeneratorCreated        WebhookEvent = "recurring_generator_created"
	WebhookRecurringGeneratorUpdated        WebhookEvent = "recurring_generator_updated"
	WebhookRecurringGeneratorRemoved        WebhookEvent = "recurring_generator_removed"
	WebhookRecurringGeneratorInvoiceCreated WebhookEvent = "recurring_generator_invoice_created"
	WebhookRecurringGeneratorPaused         WebhookEvent = "recurring_generator_paused"
	WebhookExpenseCreated                   WebhookEvent = "expense_created"
	WebhookExpenseUpdated                   WebhookEvent = "expense_updated"
	WebhookExpenseRemoved                   WebhookEvent = "expense_removed"
	WebhookExpenseRestored                  WebhookEvent = "expense_restored"
	WebhookExpenseOverdue                   WebhookEvent = "expense_overdue"
	WebhookExpensePaid                      WebhookEvent = "expense_paid"
	WebhookExpensePaymentAdded              WebhookEvent = "expense_payment_added"
	WebhookExpensePaymentRemoved            WebhookEvent = "expense_payment_removed"
	WebhookExpenseLocked                    WebhookEvent = "expense_locked"
	WebhookExpenseUnlocked                  WebhookEvent = "expense_unlocked"
	WebhookSubjectCreated                   WebhookEvent = "subject_created"
	WebhookSubjectUpdated                   WebhookEvent = "subject_updated"
	WebhookSubjectRemoved                   WebhookEvent = "subject_removed"
	WebhookInboxFileCreated                 WebhookEvent = "inbox_file_created"
	WebhookInboxFileUpdated                 WebhookEvent = "inbox_file_updated"
	WebhookInboxFileRemoved                 WebhookEvent = "inbox_file_removed"
	WebhookInboxFileRemovedAll              WebhookEvent = "inbox_file_removed_all"
	WebhookInventoryItemCreated             WebhookEvent = "inventory_item_created"
	WebhookInventoryItemUpdated             WebhookEvent = "inventory_item_updated"
	WebhookInventoryItemRemoved             WebhookEvent = "inventory_item_removed"
	WebhookInventoryItemArchived            WebhookEvent = "inventory_item_archived"
	WebhookInventoryItemUnarchived          WebhookEvent = "inventory_item_unarchived"
	WebhookInventoryMoveCreated             WebhookEvent = "inventory_move_created"
	WebhookInventoryMoveUpdated             WebhookEvent = "inventory_move_updated"
	WebhookInventoryMoveRemoved             WebhookEvent = "inventory_move_removed"
)

type WebhookEventGroup string

const (
	WebhookGroupInvoice            WebhookEventGroup = "invoice"
	WebhookGroupGenerator          WebhookEventGroup = "generator"
	WebhookGroupRecurringGenerator WebhookEventGroup = "recurring_generator"
	WebhookGroupExpense            WebhookEventGroup = "expense"
	WebhookGroupSubject            WebhookEventGroup = "subject"
	WebhookGroupInboxFile          WebhookEventGroup = "inbox_file"
	WebhookGroupInventoryItem      WebhookEventGroup = "inventory_item"
	WebhookGroupInventoryMove      WebhookEventGroup = "inventory_move"
)

type WebhookEventsOfGroup struct {
	Group  WebhookEventGroup `json:"group"`
	Events []WebhookEvent    `json:"events"`
}

var WebhookEventGroups = []WebhookEventsOfGroup{
	{WebhookGroupInvoice, []WebhookEvent{
		WebhookInvoiceCreated, WebhookInvoiceUpdated, WebhookInvoiceRemoved, WebhookInvoiceRestored, WebhookInvoiceOverdue,
		WebhookInvoicePaid, WebhookInvoicePaymentAdded, WebhookInvoicePaymentRemoved, WebhookInvoiceSent,
		WebhookInvoiceReminderSent, WebhookInvoiceLocked, WebhookInvoiceUnlocked, WebhookInvoiceCancelled,
		WebhookInvoiceCancellationRemoved, WebhookInvoiceUncollectible, WebhookInvoiceUncollectibleRemoved,
	}},
	{WebhookGroupGenerator, []WebhookEvent{
		WebhookGeneratorCreated, WebhookGeneratorUpdated, WebhookGeneratorRemoved,
	}},
	{WebhookGroupRecurringGenerator, []WebhookEvent{
		WebhookRecurringGeneratorCreated, WebhookRecurringGeneratorUpdated, WebhookRecurringGeneratorRemoved,
		WebhookRecurringGeneratorInvoiceCreated, WebhookRecurringGeneratorPaused,
	}},
	{WebhookGroupExpense, []WebhookEvent{
		WebhookExpenseCreated, WebhookExpenseUpdated, WebhookExpenseRemoved, WebhookExpenseRestored, WebhookExpenseOverdue,
		WebhookExpensePaid, WebhookExpensePaymentAdded, WebhookExpensePaymentRemoved, WebhookExpenseLocked,
		WebhookExpenseUnlocked,
	}},
	{WebhookGroupSubject, []WebhookEvent{WebhookSubjectCreated, WebhookSubjectUpdated, WebhookSubjectRemoved}},
	{WebhookGroupInboxFile, []WebhookEvent{
		WebhookInboxFileCreated, WebhookInboxFileUpdated, WebhookInboxFileRemoved, WebhookInboxFileRemovedAll,
	}},
	{WebhookGroupInventoryItem, []WebhookEvent{
		WebhookInventoryItemCreated, WebhookInventoryItemUpdated, WebhookInventoryItemRemoved, WebhookInventoryItemArchived,
		WebhookInventoryItemUnarchived,
	}},
	{WebhookGroupInventoryMove, []WebhookEvent{
		WebhookInventoryMoveCreated, WebhookInventoryMoveUpdated, WebhookInventoryMoveRemoved,
	}},
}

var WebhookEvents = allWebhookEvents()

func allWebhookEvents() []WebhookEvent {
	var events []WebhookEvent
	for _, g := range WebhookEventGroups {
		events = append(events, g.Events...)
	}
	return events
}

type WebhookDeliveryStatus string

const (
	DeliveryPending   WebhookDeliveryStatus = "pending"
	DeliveryDelivered WebhookDeliveryStatus = "delivered"
	DeliveryFailed    WebhookDeliveryStatus = "failed"
)

type Webhook struct {
	model.Model

	OverdueScannedOn      *date.Date              `json:"-"`
	PersonalAccessTokenID *int64                  `json:"-"`
	ID                    int64                   `json:"id"`
	AccountID             int64                   `json:"-"`
	URL                   string                  `json:"url"`
	Active                bool                    `json:"active"`
	AuthHeader            *string                 `json:"auth_header"`
	Secret                crypt.Encrypted[string] `json:"-"`
	Events                db.JSON[[]WebhookEvent] `json:"events"`
	CreatedAt             time.Time               `json:"created_at"`
	UpdatedAt             time.Time               `json:"updated_at"`
}

type WebhookDelivery struct {
	model.Model

	IdempotencyKey uuid.UUID               `json:"idempotency_key" db:",default"`
	ID             int64                   `json:"id"`
	AccountID      int64                   `json:"-"`
	WebhookID      int64                   `json:"webhook_id"`
	Event          WebhookEvent            `json:"event"`
	Payload        db.JSON[map[string]any] `json:"payload"`
	Status         WebhookDeliveryStatus   `json:"status"`
	Attempts       int                     `json:"attempts"`
	NextAttemptAt  *time.Time              `json:"next_attempt_at"`
	ResponseStatus *int                    `json:"response_status"`
	Error          *string                 `json:"error"`
	DeliveredAt    *time.Time              `json:"delivered_at"`
	CreatedAt      time.Time               `json:"created_at"`
}
