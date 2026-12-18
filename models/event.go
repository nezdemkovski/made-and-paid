package models

import (
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type EventName string

const (
	EventInvoiceCreated             EventName = "invoice_created"
	EventInvoiceCreatedFromTemplate EventName = "invoice_created_from_template"
	EventInvoiceUpdated             EventName = "invoice_updated"
	EventInvoiceSent                EventName = "invoice_sent"
	EventInvoicePaid                EventName = "invoice_paid"
	EventInvoicePaymentAdded        EventName = "invoice_payment_added"
	EventInvoicePaymentRemoved      EventName = "invoice_payment_removed"
	EventInvoiceCancelled           EventName = "invoice_cancelled"
	EventInvoiceUncancelled         EventName = "invoice_uncancelled"
	EventInvoiceUncollectible       EventName = "invoice_uncollectible"
	EventInvoiceReopened            EventName = "invoice_reopened"
	EventInvoiceLocked              EventName = "invoice_locked"
	EventInvoiceUnlocked            EventName = "invoice_unlocked"
	EventInvoiceDeleted             EventName = "invoice_deleted"
	EventInvoiceRestored            EventName = "invoice_restored"
	EventInvoiceIssuedFromProforma  EventName = "invoice_issued_from_proforma"
	EventInvoiceCorrected           EventName = "invoice_corrected"
	EventInvoiceEmailed             EventName = "invoice_emailed"
	EventInvoiceDueReminderSent     EventName = "invoice_due_reminder_sent"
	EventInvoiceReminderSent        EventName = "invoice_reminder_sent"
	EventInvoiceThankYouSent        EventName = "invoice_thank_you_sent"
	EventInvoiceEmailFailed         EventName = "invoice_email_failed"
	EventInvoiceRemindersExhausted  EventName = "invoice_reminders_exhausted"
	EventEetSaleRecorded            EventName = "eet_sale_recorded"
	EventEetSaleRejected            EventName = "eet_sale_rejected"
	EventEetSaleCancelled           EventName = "eet_sale_cancelled"
	EventEetCertificateRenewed      EventName = "eet_certificate_renewed"
	EventExpenseCreated             EventName = "expense_created"
	EventExpenseUpdated             EventName = "expense_updated"
	EventExpensePaid                EventName = "expense_paid"
	EventExpensePaymentAdded        EventName = "expense_payment_added"
	EventExpensePaymentRemoved      EventName = "expense_payment_removed"
	EventExpenseUnpaid              EventName = "expense_unpaid"
	EventExpenseLocked              EventName = "expense_locked"
	EventExpenseUnlocked            EventName = "expense_unlocked"
	EventExpenseDeleted             EventName = "expense_deleted"
	EventExpenseRestored            EventName = "expense_restored"
	EventExpenseCreatedRecurring    EventName = "expense_created_recurring"
	EventEstimateSent               EventName = "estimate_sent"
	EventEstimateOrdered            EventName = "estimate_ordered"
	EventEstimateOrderCancelled     EventName = "estimate_order_cancelled"
	EventEstimateRejected           EventName = "estimate_rejected"
	EventEstimateRejectionCancelled EventName = "estimate_rejection_cancelled"
	EventEstimateInvoiced           EventName = "estimate_invoiced"
	EventEstimateEmailed            EventName = "estimate_emailed"
	EventSmtpDisabled               EventName = "smtp_disabled"
	EventBankStatementImported      EventName = "bank_statement_imported"
	EventContactCreated             EventName = "contact_created"
	EventContactUpdated             EventName = "contact_updated"
	EventContactDeleted             EventName = "contact_deleted"
	EventBillingPropagated          EventName = "billing_details_propagated"
)

var InvoiceEvents = []EventName{
	EventInvoiceCreated, EventInvoiceCreatedFromTemplate, EventInvoiceUpdated, EventInvoiceSent, EventInvoicePaid,
	EventInvoicePaymentAdded, EventInvoicePaymentRemoved, EventInvoiceCancelled, EventInvoiceUncancelled,
	EventInvoiceUncollectible, EventInvoiceReopened, EventInvoiceLocked, EventInvoiceUnlocked, EventInvoiceDeleted,
	EventInvoiceRestored, EventInvoiceIssuedFromProforma, EventInvoiceCorrected, EventInvoiceEmailed,
	EventInvoiceDueReminderSent, EventInvoiceReminderSent, EventInvoiceThankYouSent, EventInvoiceEmailFailed,
	EventInvoiceRemindersExhausted, EventEetSaleRecorded, EventEetSaleRejected, EventEetSaleCancelled,
}

var ExpenseEvents = []EventName{
	EventBankStatementImported, EventExpenseCreated, EventExpenseUpdated, EventExpensePaid, EventExpensePaymentAdded,
	EventExpensePaymentRemoved, EventExpenseUnpaid, EventExpenseLocked, EventExpenseUnlocked, EventExpenseDeleted,
	EventExpenseRestored, EventExpenseCreatedRecurring,
}

var EstimateEvents = []EventName{
	EventEstimateSent, EventEstimateOrdered,
	EventEstimateOrderCancelled, EventEstimateRejected, EventEstimateRejectionCancelled, EventEstimateInvoiced,
	EventEstimateEmailed,
}

var EventNames = slices.Concat(InvoiceEvents, ExpenseEvents, EstimateEvents, []EventName{
	EventSmtpDisabled, EventContactCreated, EventContactUpdated, EventContactDeleted, EventBillingPropagated, EventEetCertificateRenewed,
})

type EventCategory string

const (
	EventsPayments EventCategory = "payments"
	EventsChanges  EventCategory = "changes"
	EventsDeleted  EventCategory = "deleted"
)

var EventCategories = []EventCategory{EventsPayments, EventsChanges, EventsDeleted}

var (
	PaymentEvents = []EventName{
		EventInvoicePaid, EventInvoicePaymentAdded, EventInvoicePaymentRemoved, EventExpensePaid, EventExpensePaymentAdded,
		EventExpensePaymentRemoved, EventExpenseUnpaid, EventBankStatementImported,
	}
	DeletedEvents = []EventName{EventInvoiceDeleted, EventExpenseDeleted}
)

type EventActorKind string

const (
	EventActorMember EventActorKind = "member"
	EventActorAPI    EventActorKind = "api"
	EventActorSystem EventActorKind = "system"
)

type EventActor struct {
	Kind         EventActorKind `json:"kind"`
	MembershipID int64          `json:"membership_id,omitempty"`
	Name         string         `json:"name,omitempty"`
}

type Event struct {
	model.Model

	Actor      *db.JSON[EventActor] `json:"actor"`
	ID         int64                `json:"id"`
	AccountID  int64                `json:"-"`
	Name       EventName            `json:"name"`
	InvoiceID  *int64               `json:"invoice_id"`
	ExpenseID  *int64               `json:"expense_id"`
	EstimateID *int64               `json:"estimate_id"`
	ContactID  *int64               `json:"contact_id"`
	Detail     *string              `json:"detail"`
	CreatedAt  time.Time            `json:"created_at"`
}

type EventView struct {
	Actor            *db.JSON[EventActor] `json:"actor" db:"actor"`
	ID               int64                `json:"id" db:"id"`
	Name             EventName            `json:"name" db:"name"`
	Detail           *string              `json:"detail" db:"detail"`
	CreatedAt        time.Time            `json:"created_at" db:"created_at"`
	InvoiceID        *int64               `json:"invoice_id" db:"invoice_id"`
	InvoiceNumber    *string              `json:"invoice_number" db:"invoice_number"`
	ExpenseID        *int64               `json:"expense_id" db:"expense_id"`
	ExpenseNumber    *string              `json:"expense_number" db:"expense_number"`
	EstimateID       *int64               `json:"estimate_id" db:"estimate_id"`
	EstimateNumber   *string              `json:"estimate_number" db:"estimate_number"`
	ContactID        *int64               `json:"contact_id" db:"contact_id"`
	ContactName      *string              `json:"contact_name" db:"contact_name"`
	DocumentTotal    *numeric.Decimal     `json:"document_total" db:"document_total"`
	DocumentCurrency *string              `json:"document_currency" db:"document_currency"`
}
