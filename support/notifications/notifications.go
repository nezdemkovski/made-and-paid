package notifications

import (
	"context"

	"cmp"
	"slices"
	"strings"

	"go.laravel.com/lang"

	"app/models"
	"app/support/feeds"
)

func GroupOf(t feeds.Todo) (models.NotificationGroup, bool) {
	switch t.Kind {
	case models.TodoUnpairedPayment:
		if t.Movement != nil && t.Movement.Amount.Sign() > 0 {
			return models.NotifyUnpairedPaymentsIncoming, true
		}
		return models.NotifyUnpairedPaymentsOutgoing, true
	case models.TodoExpenseDue:
		return models.NotifyExpenseDueDateReminder, true
	case models.TodoInvoiceOverdue:
		return models.NotifyInvoiceOverdue, true
	case models.TodoRecurringExpense:
		return models.NotifyExpenseGenerators, true
	case models.TodoDealNextStep:
		return models.NotifyDealNextStepsDueToday, true
	}
	return "", false
}

func Describe(ctx context.Context, t feeds.Todo) string {
	parts := []string{}
	add := func(s string) {
		if s != "" {
			parts = append(parts, s)
		}
	}
	if m := t.Movement; m != nil {
		add(feeds.Money(ctx, m.Amount, m.Currency))
		add(feeds.Date(ctx, m.PaidOn))
		if m.PaymentReference != "" {
			add(lang.Get(ctx, "notifications.paymentReference", "reference", m.PaymentReference))
		}
		add(m.Counterparty)
		return strings.Join(parts, ", ")
	}
	if t.Kind == models.TodoRecurringExpense {
		return t.ExpenseGeneratorName
	}
	if t.Kind == models.TodoDealNextStep {
		add(t.DealName + ": " + t.StepName)
		if t.DueOn != nil {
			add(lang.Get(ctx, "notifications.stepDue", "date", feeds.Date(ctx, *t.DueOn)))
		}
		return strings.Join(parts, ", ")
	}
	add(cmp.Or(t.InvoiceNumber, t.ExpenseNumber))
	add(t.Counterparty)
	if t.Amount != nil && t.Currency != "" {
		add(feeds.Money(ctx, *t.Amount, t.Currency))
	}
	if t.DueOn != nil {
		add(lang.Get(ctx, "notifications.due", "date", feeds.Date(ctx, *t.DueOn)))
	}
	return strings.Join(parts, ", ")
}

type Section struct {
	Group models.NotificationGroup
	Title string
	Lines []string
}

func Sections(ctx context.Context, enabled []models.NotificationGroup, lines map[models.NotificationGroup][]string) []Section {
	out := []Section{}
	for _, g := range models.NotificationGroups {
		if len(lines[g]) > 0 && slices.Contains(enabled, g) {
			out = append(out, Section{Group: g, Title: lang.Get(ctx, "notifications.group."+string(g)), Lines: lines[g]})
		}
	}
	return out
}
