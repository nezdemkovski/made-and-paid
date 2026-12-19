package notifications

import (
	"cmp"
	"slices"
	"strings"

	"app/lang"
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

func Describe(tag lang.Tag, t feeds.Todo) string {
	parts := []string{}
	add := func(s string) {
		if s != "" {
			parts = append(parts, s)
		}
	}
	if m := t.Movement; m != nil {
		add(feeds.Money(tag, m.Amount, m.Currency))
		add(feeds.Date(tag, m.PaidOn))
		if m.PaymentReference != "" {
			add(tag.T("notifications.paymentReference", "reference", m.PaymentReference))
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
			add(tag.T("notifications.stepDue", "date", feeds.Date(tag, *t.DueOn)))
		}
		return strings.Join(parts, ", ")
	}
	add(cmp.Or(t.InvoiceNumber, t.ExpenseNumber))
	add(t.Counterparty)
	if t.Amount != nil && t.Currency != "" {
		add(feeds.Money(tag, *t.Amount, t.Currency))
	}
	if t.DueOn != nil {
		add(tag.T("notifications.due", "date", feeds.Date(tag, *t.DueOn)))
	}
	return strings.Join(parts, ", ")
}

type Section struct {
	Group models.NotificationGroup
	Title string
	Lines []string
}

func Sections(tag lang.Tag, enabled []models.NotificationGroup, lines map[models.NotificationGroup][]string) []Section {
	out := []Section{}
	for _, g := range models.NotificationGroups {
		if len(lines[g]) > 0 && slices.Contains(enabled, g) {
			out = append(out, Section{Group: g, Title: tag.T("notifications.group." + string(g)), Lines: lines[g]})
		}
	}
	return out
}
