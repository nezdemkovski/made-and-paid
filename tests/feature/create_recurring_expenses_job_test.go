package feature_test

import (
	"slices"
	"testing"
)

func TestDueRecurringExpensesAreCreatedOnTheirDaysAndOnlyOnce(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2027-01-30"))
	supplier := asseco(t, client)
	g := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"start_on": "2027-01-31", "end_on": "2027-04-30"}))

	client.Command("expenses:create-recurring").AssertSuccessful()
	client.AssertDatabaseCount("expenses", 0)

	client.TravelTo(day(t, "2027-01-31"))
	client.Command("expenses:create-recurring").AssertSuccessful()
	client.Command("expenses:create-recurring").AssertSuccessful()
	if got := len(createdFrom(t, client, g.ID)); got != 1 {
		t.Fatalf("created %d expenses, want 1", got)
	}

	client.TravelTo(day(t, "2027-05-15"))
	client.Command("expenses:create-recurring").AssertSuccessful()

	created := createdFrom(t, client, g.ID)
	days := []string{}
	for _, e := range created {
		days = append(days, e.IssuedOn.String())
		if !e.Draft || e.Number != nil {
			t.Errorf("expense %d is not a draft without a number", e.ID)
		}
	}
	if want := []string{"2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30"}; !slices.Equal(days, want) {
		t.Errorf("created on %v, want %v", days, want)
	}
	expenseGeneratorPage(client, g.ID).
		AssertProp("generator.occurrences", 4).AssertProp("generator.next_occurrence_on", nil).AssertProp("generator.active", false)
}

func TestPausedAndOtherAccountsRecurringExpensesKeepTheirOwn(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-02"))
	supplier := asseco(t, client)
	paused := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, map[string]any{"active": false}))
	foreign := stranger(client)
	alienSupplier := addContact(t, foreign, map[string]any{"name": "Cizí dodavatel"})
	alien := saveExpenseGenerator(t, foreign, expenseGeneratorForm(alienSupplier.ID, map[string]any{"draft": false}))

	client.TravelTo(day(t, "2026-12-03"))
	client.Command("expenses:create-recurring").AssertSuccessful()

	if n := len(createdFrom(t, client, paused.ID)); n != 0 {
		t.Errorf("created %d expenses from a paused recurring expense", n)
	}
	alienExpenses := createdFrom(t, client, alien.ID)
	if len(alienExpenses) != 1 || alienExpenses[0].AccountID == account.ID || alienExpenses[0].Number == nil {
		t.Errorf("the other account's expenses %+v", alienExpenses)
	}
	expenseList(client, "").AssertProp("expenses.total", 0)
	expenseList(foreign, "").AssertProp("expenses.total", 1)
}
