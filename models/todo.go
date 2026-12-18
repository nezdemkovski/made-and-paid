package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type TodoKind string

const (
	TodoUnpairedPayment  TodoKind = "unpaired_payment"
	TodoExpenseDue       TodoKind = "expense_due"
	TodoInvoiceOverdue   TodoKind = "invoice_overdue"
	TodoRecurringExpense TodoKind = "recurring_expense"
	TodoDealNextStep     TodoKind = "deal_next_step"
	TodoProformaPaid     TodoKind = "proforma_paid"
	TodoEetSaleRejected  TodoKind = "eet_sale_rejected"
	TodoEetCertificate   TodoKind = "eet_certificate"
	TodoEetSaleUnsent    TodoKind = "eet_sale_unsent"
)

func (m Membership) CanResolveTodos() bool {
	return m.Role == RoleOwner || m.Role == RoleWrite
}

func (m Membership) VisibleTodoKinds(eet bool) []TodoKind {
	kinds := []TodoKind{TodoDealNextStep}
	if m.CanView(SectionInvoices) {
		kinds = append(kinds, TodoInvoiceOverdue)
		if eet {
			kinds = append(kinds, TodoEetSaleRejected, TodoEetSaleUnsent)
		}
		if m.CanResolveTodos() {
			kinds = append(kinds, TodoProformaPaid)
		}
	}
	if m.CanView(SectionExpenses) {
		kinds = append(kinds, TodoUnpairedPayment, TodoExpenseDue, TodoRecurringExpense)
	}
	if eet && m.Role == RoleOwner {
		kinds = append(kinds, TodoEetCertificate)
	}
	return kinds
}

type TodoCategory string

const (
	TodosUnpairedPayments TodoCategory = "unpaired_payments"
	TodosReminders        TodoCategory = "reminders"
	TodosOthers           TodoCategory = "others"
)

var TodoCategories = []TodoCategory{TodosUnpairedPayments, TodosReminders, TodosOthers}

func (k TodoKind) Category() TodoCategory {
	switch k {
	case TodoUnpairedPayment:
		return TodosUnpairedPayments
	case TodoRecurringExpense, TodoProformaPaid, TodoEetSaleRejected, TodoEetCertificate, TodoEetSaleUnsent:
		return TodosOthers
	}
	return TodosReminders
}

type TodoCompletion string

const (
	TodosOpen      TodoCompletion = "open"
	TodosCompleted TodoCompletion = "completed"
)

var TodoCompletions = []TodoCompletion{TodosOpen, TodosCompleted}

type RecurringExpenseResult string

const (
	RecurringExpenseDraft   RecurringExpenseResult = "draft"
	RecurringExpenseCreated RecurringExpenseResult = "expense"
)

type Todo struct {
	model.Model

	ID                 int64        `json:"id"`
	AccountID          int64        `json:"-"`
	Kind               TodoKind     `json:"kind"`
	Category           TodoCategory `json:"category"`
	Key                string       `json:"-"`
	Detail             *string      `json:"detail"`
	BankMovementID     *int64       `json:"bank_movement_id"`
	InvoiceID          *int64       `json:"invoice_id"`
	ExpenseID          *int64       `json:"expense_id"`
	ExpenseGeneratorID *int64       `json:"expense_generator_id"`
	DealNextStepID     *int64       `json:"deal_next_step_id"`
	ResolvedAt         *time.Time   `json:"resolved_at"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at"`
}

type TodoSummary struct {
	All              int `json:"all"`
	UnpairedPayments int `json:"unpaired_payments"`
	UnpairedIncoming int `json:"unpaired_incoming"`
	UnpairedOutgoing int `json:"unpaired_outgoing"`
	Reminders        int `json:"reminders"`
	Others           int `json:"others"`
}

type TodoCounts struct {
	UnpairedPayments int `json:"unpaired_payments"`
	Reminders        int `json:"reminders"`
	Others           int `json:"others"`
}

type TodoRow struct {
	ID                   int64            `db:"id" json:"id"`
	Kind                 TodoKind         `db:"kind" json:"kind"`
	Category             TodoCategory     `db:"category" json:"category"`
	Detail               *string          `db:"detail" json:"detail"`
	BankMovementID       *int64           `db:"bank_movement_id" json:"-"`
	InvoiceID            *int64           `db:"invoice_id" json:"invoice_id"`
	ExpenseID            *int64           `db:"expense_id" json:"expense_id"`
	ExpenseGeneratorID   *int64           `db:"expense_generator_id" json:"expense_generator_id"`
	ResolvedAt           *time.Time       `db:"resolved_at" json:"resolved_at"`
	CreatedAt            time.Time        `db:"created_at" json:"created_at"`
	InvoiceNumber        *string          `db:"invoice_number" json:"invoice_number"`
	ExpenseNumber        *string          `db:"expense_number" json:"expense_number"`
	Counterparty         *string          `db:"counterparty" json:"counterparty"`
	DueOn                *date.Date       `db:"due_on" json:"due_on"`
	Amount               *numeric.Decimal `db:"amount" json:"amount"`
	Currency             *string          `db:"currency" json:"currency"`
	ExpenseGeneratorName *string          `db:"expense_generator_name" json:"expense_generator_name"`
	DealID               *int64           `db:"deal_id" json:"deal_id"`
	DealName             *string          `db:"deal_name" json:"deal_name"`
	StepName             *string          `db:"step_name" json:"step_name"`
}
