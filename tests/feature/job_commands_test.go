package feature_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheRecurringInvoicesAreIssuedForTheGivenDayOnDemand(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04", "end_on": "2027-01-10"}))
	other := stranger(client)
	theirs := saveGenerator(t, other, recurringForm(asseco(t, other).ID, map[string]any{"start_on": "2026-12-04"}))

	client.Command("invoices:issue-recurring").AssertSuccessful().AssertErrorOutputContains("Issued 0 invoices.")
	client.Command("invoices:issue-recurring --date=2027-01-10").AssertSuccessful().AssertErrorOutputContains("Issued 4 invoices.")

	if got := issuedDays(issuedFrom(t, client, g.ID)); !slices.Equal(got, []string{"2026-12-04", "2027-01-04"}) {
		t.Errorf("issued on %v", got)
	}
	generatorPage(client, g.ID).AssertProp("generator.state", "finished")
	if got := issuedDays(issuedFrom(t, client, theirs.ID)); !slices.Equal(got, []string{"2026-12-04", "2027-01-04"}) {
		t.Errorf("the other account's issued on %v", got)
	}
	client.Command("invoices:issue-recurring --date=2027-01-10").AssertSuccessful().AssertErrorOutputContains("Issued 0 invoices.")
	client.Command("invoices:issue-recurring --date=10.1.2027").AssertExitCode(2)
}

func TestTheRecurringExpensesAreCreatedForTheGivenDayOnDemand(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2027-01-30"))
	g := saveExpenseGenerator(t, client, expenseGeneratorForm(asseco(t, client).ID, map[string]any{"start_on": "2027-01-31"}))

	client.Command("expenses:create-recurring --date=2027-03-01").AssertSuccessful().AssertErrorOutputContains("Created 2 expenses.")

	days := []string{}
	for _, e := range createdFrom(t, client, g.ID) {
		days = append(days, e.IssuedOn.String())
	}
	if want := []string{"2027-01-31", "2027-02-28"}; !slices.Equal(days, want) {
		t.Errorf("created on %v, want %v", days, want)
	}
}

func TestTheRemindersAreSentForTheGivenDayOnDemand(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-02"))
	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send", "overdue_reminder_days": 3})
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, map[string]any{"due": 7}))

	client.Command("emails:send-reminders").AssertSuccessful().AssertErrorOutputContains("Sent 0 reminders.")
	assertSubjects(t, emails)
	client.Command("emails:send-reminders --date=2026-11-12").AssertSuccessful().AssertErrorOutputContains("Sent 1 reminders.")
	assertSubjects(t, emails, "[PO SPLATNOSTI] Faktura č. "+*inv.Number)
}

func TestTheMorningSummaryGoesOutForTheGivenDayBeforeTheMorning(t *testing.T) {
	client, _ := ownerClient(t)
	preferCzechNotices(t, client)
	emails := mailtest.New(client)
	owner := userOf(t, client)
	notify(t, client, "expense_due_date_reminder", true)
	client.TravelTo(moment(t, "2026-12-02T10:00:00Z"))
	expense := record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-05"}))
	client.Command("todos:scan").AssertSuccessful()
	client.TravelTo(moment(t, "2026-12-03T04:00:00Z"))

	client.Command("notifications:send-digests").AssertSuccessful().AssertErrorOutputContains("Sent 0 summaries.")
	client.Command("notifications:send-digests --date=2026-12-03").AssertSuccessful().AssertErrorOutputContains("Sent 1 summaries.")

	sent := digests(emails)
	if len(sent) != 1 || !sent[0].HasTo(owner.Email) || !strings.Contains(sent[0].Text, "Splatnost nákladu (1)") || !strings.Contains(sent[0].Text, *expense.Number) {
		t.Fatalf("summaries %+v", sent)
	}
	client.Command("notifications:send-digests --date=2026-12-03").AssertSuccessful().AssertErrorOutputContains("Sent 0 summaries.")
}

func TestTheMonthlySummaryGoesOutForTheMonthBeforeTheGivenDayOnDemand(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(day(t, "2026-12-03"))
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	preferCzechNotices(t, client)
	emails := mailtest.New(client)
	issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"issued_on": "2026-12-03"}))

	client.Command("notifications:send-monthly-summaries").AssertSuccessful().AssertErrorOutputContains("Sent 0 summaries.")
	client.Command("notifications:send-monthly-summaries --date=2027-01-01").AssertSuccessful().AssertErrorOutputContains("Sent 1 summaries.")

	sent := monthlySummaries(emails)
	if len(sent) != 1 || sent[0].Subject != "Měsíční souhrn za prosinec 2026" || !strings.Contains(sent[0].Text, "Vystaveno: ") {
		t.Fatalf("summaries %+v", sent)
	}
}
