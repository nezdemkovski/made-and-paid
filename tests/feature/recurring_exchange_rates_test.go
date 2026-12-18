package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
)

func TestRecurringDocumentsKeepManualRatesUntilTheCompanySetsAFixedRate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"country": "DE", "name": "Studio"}).AssertRedirect("/dashboard")
	contact := addContact(t, client, map[string]any{"country": "DE", "name": "Partner", "type": "both"})
	fields := map[string]any{"start_on": "2027-01-03", "currency": "USD", "exchange_rate": "0.9137", "lines": []any{line("Design", "1", "100", "0")}}
	invoice := saveGenerator(t, client, recurringForm(contact.ID, fields))
	expense := saveExpenseGenerator(t, client, expenseGeneratorForm(contact.ID, fields))
	fx := httpclienttest.New(client)
	verify := func(on, rate, total string) {
		t.Helper()
		client.TravelTo(day(t, on))
		client.Command("invoices:issue-recurring").AssertSuccessful()
		client.Command("expenses:create-recurring").AssertSuccessful()
		for table, id := range map[string]int64{"invoices": invoice.ID, "expenses": expense.ID} {
			client.AssertDatabaseHas(table, db.Values{"generator_id": id, "issued_on": on, "currency": "USD", "exchange_rate": rate, "total_local": total})
		}
	}
	verify("2027-01-03", "0.9137", "91.37")
	fixed := submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "USD", "rate": "0.95"}).
		AssertRedirect("/settings/exchange-rates").Prop[exchangeRate]("rates.0")
	verify("2027-02-03", "0.95", "95.00")
	submit(t, client, http.MethodDelete, "/settings/exchange-rates/"+itoa(fixed.ID), nil).AssertRedirect("/settings/exchange-rates")
	verify("2027-03-03", "0.9137", "91.37")
	fx.AssertNothingSent()
}
