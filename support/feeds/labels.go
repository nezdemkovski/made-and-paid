package feeds

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/lang"
	"app/models"
	"app/support/documents"
)

func Money(tag lang.Tag, amount numeric.Decimal, currency string) string {
	return documents.FormatMoney(amount, currency, models.Language(tag))
}

func Date(tag lang.Tag, d date.Date) string {
	return documents.FormatDate(d, models.Language(tag))
}

func EventText(tag lang.Tag, name models.EventName, detail *string, currency string) string {
	key := "feeds.event." + string(name)
	label := string(name)
	if tag.Has(key) {
		label = tag.T(key)
	}
	if detail == nil || *detail == "" {
		return label
	}
	switch name {
	case models.EventInvoicePaymentAdded:
		if amount, err := numeric.Parse(*detail); err == nil {
			return label + " (" + Money(tag, amount, currency) + ")"
		}
	case models.EventExpensePaymentAdded:
		if amount, err := numeric.Parse(*detail); err == nil {
			return label + " " + Money(tag, amount, currency)
		}
	case models.EventInvoiceCreatedFromTemplate, models.EventExpenseCreatedRecurring:
		return label + " " + *detail
	}
	return label
}

type Movement struct {
	Amount           numeric.Decimal
	Currency         string
	Counterparty     string
	PaidOn           date.Date
	PaymentReference string
}

type Todo struct {
	Kind                 models.TodoKind
	CreatedAs            models.RecurringExpenseResult
	InvoiceNumber        string
	ExpenseNumber        string
	Counterparty         string
	DueOn                *date.Date
	Amount               *numeric.Decimal
	Currency             string
	ExpenseGeneratorName string
	DealName             string
	StepName             string
	Movement             *Movement
}

func TodoText(tag lang.Tag, t Todo) string {
	var tail strings.Builder
	if t.Counterparty != "" {
		tail.WriteString(" · " + t.Counterparty)
	}
	if t.Amount != nil && t.Currency != "" {
		tail.WriteString(" · " + Money(tag, *t.Amount, t.Currency))
	}
	due := ""
	if t.DueOn != nil {
		due = Date(tag, *t.DueOn)
	}
	switch t.Kind {
	case models.TodoUnpairedPayment:
		text := tag.T("feeds.todo.unpairedIncoming")
		m := t.Movement
		if m == nil {
			return text
		}
		if m.Amount.Sign() < 0 {
			text = tag.T("feeds.todo.unpairedOutgoing")
		}
		text += " " + Money(tag, m.Amount, m.Currency)
		if m.Counterparty != "" {
			text += " · " + m.Counterparty
		}
		return text
	case models.TodoExpenseDue:
		return tag.T("feeds.todo.expenseDue", "number", t.ExpenseNumber, "due", due) + tail.String()
	case models.TodoInvoiceOverdue:
		return tag.T("feeds.todo.invoiceOverdue", "number", t.InvoiceNumber) + tail.String()
	case models.TodoProformaPaid:
		return tag.T("feeds.todo.proformaPaid", "number", t.InvoiceNumber) + tail.String()
	case models.TodoRecurringExpense:
		if t.CreatedAs == models.RecurringExpenseDraft {
			return tag.T("feeds.todo.recurringDraft", "generator", t.ExpenseGeneratorName)
		}
		return tag.T("feeds.todo.recurringExpense", "number", t.ExpenseNumber, "generator", t.ExpenseGeneratorName)
	case models.TodoEetSaleRejected:
		return tag.T("feeds.todo.eetSaleRejected", "number", t.InvoiceNumber) + tail.String()
	case models.TodoEetSaleUnsent:
		return tag.T("feeds.todo.eetSaleUnsent", "number", t.InvoiceNumber)
	case models.TodoEetCertificate:
		return tag.T("feeds.todo.eetCertificate")
	case models.TodoDealNextStep:
		return tag.T("feeds.todo.dealNextStep", "deal", t.DealName, "step", t.StepName, "due", due)
	}
	return string(t.Kind)
}
