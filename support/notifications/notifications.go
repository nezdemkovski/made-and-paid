package notifications

import (
	"cmp"
	"slices"
	"strings"

	"app/models"
	"app/support/feeds"
)

var groupTitles = map[models.NotificationGroup]struct{ czech, english, german string }{
	models.NotifyUnpairedPaymentsIncoming: {"Nespárované příchozí platby", "Unmatched incoming payments", "Nicht zugeordnete eingehende Zahlungen"},
	models.NotifyUnpairedPaymentsOutgoing: {"Nespárované odchozí platby", "Unmatched outgoing payments", "Nicht zugeordnete ausgehende Zahlungen"},
	models.NotifyExpenseDueDateReminder:   {"Splatnost nákladu", "Expense due", "Fällige Ausgaben"},
	models.NotifyDealNextStepsDueToday:    {"Další krok obchodního případu", "Next deal step", "Nächster Schritt im Deal"},
	models.NotifyInvoiceOverdue:           {"Faktura zůstává po poslední upomínce neuhrazená", "Unpaid after the final reminder", "Nach der letzten Zahlungserinnerung weiterhin offen"},
	models.NotifyInsufficientInventory:    {"Vyčerpané zásoby na skladě", "Out of stock", "Nicht mehr auf Lager"},
	models.NotifyVatTurnover:              {"Limit obratu pro DPH", "VAT turnover threshold", "Umsatzgrenze für die Umsatzsteuer"},
	models.NotifyEmails:                   {"Emaily", "Emails", "E-Mails"},
	models.NotifySubjects:                 {"Kontakty", "Contacts", "Kontakte"},
	models.NotifyIntegrations:             {"Integrace", "Integrations", "Integrationen"},
	models.NotifyInvoiceGenerators:        {"Pravidelné faktury", "Recurring invoices", "Wiederkehrende Rechnungen"},
	models.NotifyExpenseGenerators:        {"Pravidelné náklady", "Recurring expenses", "Wiederkehrende Ausgaben"},
	models.NotifyInbox:                    {"Doklady ke zpracování", "Expense inbox", "Belegeingang"},
}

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

func Describe(locale feeds.Locale, t feeds.Todo) string {
	parts := []string{}
	add := func(s string) {
		if s != "" {
			parts = append(parts, s)
		}
	}
	if m := t.Movement; m != nil {
		add(locale.Money(m.Amount, m.Currency))
		add(locale.Date(m.PaidOn))
		if m.PaymentReference != "" {
			add(locale.Text("VS ", "Payment reference ", "Verwendungszweck ") + m.PaymentReference)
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
			add(locale.Text("termín ", "due ", "fällig am ") + locale.Date(*t.DueOn))
		}
		return strings.Join(parts, ", ")
	}
	add(cmp.Or(t.InvoiceNumber, t.ExpenseNumber))
	add(t.Counterparty)
	if t.Amount != nil && t.Currency != "" {
		add(locale.Money(*t.Amount, t.Currency))
	}
	if t.DueOn != nil {
		add(locale.Text("splatnost ", "due ", "fällig am ") + locale.Date(*t.DueOn))
	}
	return strings.Join(parts, ", ")
}

type Section struct {
	Group models.NotificationGroup
	Title string
	Lines []string
}

func Sections(locale feeds.Locale, enabled []models.NotificationGroup, lines map[models.NotificationGroup][]string) []Section {
	out := []Section{}
	for _, g := range models.NotificationGroups {
		if len(lines[g]) > 0 && slices.Contains(enabled, g) {
			out = append(out, Section{Group: g, Title: locale.Text(groupTitles[g].czech, groupTitles[g].english, groupTitles[g].german), Lines: lines[g]})
		}
	}
	return out
}
