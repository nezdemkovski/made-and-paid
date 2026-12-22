package feeds

import (
	"context"

	"strings"

	"go.laravel.com/lang"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/models"
	"app/support/documents"
)

func Money(ctx context.Context, amount numeric.Decimal, currency string) string {
	return documents.FormatMoney(amount, currency, models.Language(languages.Of(ctx)))
}

func Date(ctx context.Context, d date.Date) string {
	return documents.FormatDate(d, models.Language(languages.Of(ctx)))
}

func EventText(ctx context.Context, name models.EventName, detail *string, currency string) string {
	key := "feeds.event." + string(name)
	label := string(name)
	if languages.Has(ctx, key) {
		label = lang.Get(ctx, key)
	}
	if detail == nil || *detail == "" {
		return label
	}
	switch name {
	case models.EventInvoicePaymentAdded:
		if amount, err := numeric.Parse(*detail); err == nil {
			return label + " (" + Money(ctx, amount, currency) + ")"
		}
	case models.EventExpensePaymentAdded:
		if amount, err := numeric.Parse(*detail); err == nil {
			return label + " " + Money(ctx, amount, currency)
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

func TodoText(ctx context.Context, t Todo) string {
	var tail strings.Builder
	if t.Counterparty != "" {
		tail.WriteString(" · " + t.Counterparty)
	}
	if t.Amount != nil && t.Currency != "" {
		tail.WriteString(" · " + Money(ctx, *t.Amount, t.Currency))
	}
	due := ""
	if t.DueOn != nil {
		due = Date(ctx, *t.DueOn)
	}
	switch t.Kind {
	case models.TodoUnpairedPayment:
		text := lang.Get(ctx, "feeds.todo.unpairedIncoming")
		m := t.Movement
		if m == nil {
			return text
		}
		if m.Amount.Sign() < 0 {
			text = lang.Get(ctx, "feeds.todo.unpairedOutgoing")
		}
		text += " " + Money(ctx, m.Amount, m.Currency)
		if m.Counterparty != "" {
			text += " · " + m.Counterparty
		}
		return text
	case models.TodoExpenseDue:
		return lang.Get(ctx, "feeds.todo.expenseDue", "number", t.ExpenseNumber, "due", due) + tail.String()
	case models.TodoInvoiceOverdue:
		return lang.Get(ctx, "feeds.todo.invoiceOverdue", "number", t.InvoiceNumber) + tail.String()
	case models.TodoProformaPaid:
		return lang.Get(ctx, "feeds.todo.proformaPaid", "number", t.InvoiceNumber) + tail.String()
	case models.TodoRecurringExpense:
		if t.CreatedAs == models.RecurringExpenseDraft {
			return lang.Get(ctx, "feeds.todo.recurringDraft", "generator", t.ExpenseGeneratorName)
		}
		return lang.Get(ctx, "feeds.todo.recurringExpense", "number", t.ExpenseNumber, "generator", t.ExpenseGeneratorName)
	case models.TodoEetSaleRejected:
		return lang.Get(ctx, "feeds.todo.eetSaleRejected", "number", t.InvoiceNumber) + tail.String()
	case models.TodoEetSaleUnsent:
		return lang.Get(ctx, "feeds.todo.eetSaleUnsent", "number", t.InvoiceNumber)
	case models.TodoEetCertificate:
		return lang.Get(ctx, "feeds.todo.eetCertificate")
	case models.TodoDealNextStep:
		return lang.Get(ctx, "feeds.todo.dealNextStep", "deal", t.DealName, "step", t.StepName, "due", due)
	}
	return string(t.Kind)
}
