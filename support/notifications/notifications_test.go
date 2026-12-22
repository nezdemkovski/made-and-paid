package notifications

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/feeds"
)

func day(y int, m time.Month, d int) date.Date {
	return date.Of(time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
}

func plain(s string) string { return strings.ReplaceAll(s, " ", " ") }

func TestTodosFallIntoTheirGroups(t *testing.T) {
	incoming := feeds.Todo{Kind: models.TodoUnpairedPayment, Movement: &feeds.Movement{Amount: numeric.MustParse("10")}}
	outgoing := feeds.Todo{Kind: models.TodoUnpairedPayment, Movement: &feeds.Movement{Amount: numeric.MustParse("-10")}}
	for todo, want := range map[*feeds.Todo]models.NotificationGroup{
		&incoming:                           models.NotifyUnpairedPaymentsIncoming,
		&outgoing:                           models.NotifyUnpairedPaymentsOutgoing,
		{Kind: models.TodoExpenseDue}:       models.NotifyExpenseDueDateReminder,
		{Kind: models.TodoInvoiceOverdue}:   models.NotifyInvoiceOverdue,
		{Kind: models.TodoRecurringExpense}: models.NotifyExpenseGenerators,
	} {
		if got, ok := GroupOf(*todo); !ok || got != want {
			t.Errorf("%s: %q", todo.Kind, got)
		}
	}
}

func TestATodoIsDescribedOnOneLine(t *testing.T) {
	czech := languagestest.Context(t, models.LanguageCzech.Tag())
	english := languagestest.Context(t, languages.English)
	due := day(2026, time.December, 4)
	amount := numeric.MustParse("1210")
	if got := plain(Describe(czech, feeds.Todo{Kind: models.TodoExpenseDue, ExpenseNumber: "N1", Counterparty: "Asseco", Amount: &amount, Currency: "CZK", DueOn: &due})); got != "N1, Asseco, 1 210,00 Kč, splatnost 04. 12. 2026" {
		t.Errorf("expense: %q", got)
	}
	payment := feeds.Todo{Kind: models.TodoUnpairedPayment, Movement: &feeds.Movement{
		Amount: numeric.MustParse("500"), Currency: "CZK", PaidOn: due, PaymentReference: "2026001", Counterparty: "Novák",
	}}
	if got := Describe(english, payment); !strings.Contains(got, "Payment reference 2026001") {
		t.Errorf("payment: %q", got)
	}
	if got := plain(Describe(czech, payment)); got != "500,00 Kč, 04. 12. 2026, VS 2026001, Novák" {
		t.Errorf("payment: %q", got)
	}
}

func TestTheDigestListsItsSectionsInGroupOrder(t *testing.T) {
	czech := languagestest.Context(t, models.LanguageCzech.Tag())
	sections := Sections(czech, []models.NotificationGroup{models.NotifyInbox, models.NotifyExpenseDueDateReminder, models.NotifyInvoiceOverdue},
		map[models.NotificationGroup][]string{
			models.NotifyInvoiceOverdue:         {"2026-0001"},
			models.NotifyExpenseDueDateReminder: {"N1", "N2"},
			models.NotifyEmails:                 {"left out"},
		})
	if len(sections) != 2 || sections[0].Title != "Splatnost nákladu" || len(sections[0].Lines) != 2 ||
		sections[1].Group != models.NotifyInvoiceOverdue {
		t.Errorf("%+v", sections)
	}
}

func TestEveryNotificationGroupHasATitle(t *testing.T) {
	lines := map[models.NotificationGroup][]string{}
	for _, g := range models.NotificationGroups {
		lines[g] = []string{"line"}
	}
	for _, s := range Sections(languagestest.Context(t, languages.English), models.NotificationGroups, lines) {
		if strings.HasPrefix(s.Title, "notifications.") {
			t.Errorf("group %s has no title", s.Group)
		}
	}
}
