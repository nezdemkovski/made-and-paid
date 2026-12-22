package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

func ownerIn(t *testing.T, client *laraveltest.Client, country string) *laraveltest.Client {
	t.Helper()
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Firma "+country)
	companyIn(t, client, account, country)
	return client.ActingAs(&user)
}

func TestANewInvoiceStartsOnTheAccountsLocalDate(t *testing.T) {
	client, _ := ownerClient(t)
	american := ownerIn(t, client, "US")
	newZealander := ownerIn(t, client, "NZ")

	client.TravelTo(moment(t, "2026-12-03T23:30:00Z"))
	client.Get("/invoices/create").AssertOK().AssertProp("values.issued_on", "2026-12-04")
	american.Get("/invoices/create").AssertOK().AssertProp("values.issued_on", "2026-12-03")

	client.TravelTo(moment(t, "2026-12-03T12:00:00Z"))
	client.Get("/invoices/create").AssertOK().AssertProp("values.issued_on", "2026-12-03")
	newZealander.Get("/invoices/create").AssertOK().AssertProp("values.issued_on", "2026-12-04")
}

func TestAnInvoiceIsOverdueFromTheAccountsNextDay(t *testing.T) {
	client, guest, _ := ownerAndGuest(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-11-19", "due": 14}))
	token := tokenOf(t, client, inv.ID)

	client.TravelTo(moment(t, "2026-12-03T22:30:00Z"))
	invoicePage(client, inv.ID).AssertProp("invoice.due_on", "2026-12-03").AssertProp("invoice.display_status", "open")

	client.TravelTo(moment(t, "2026-12-03T23:30:00Z"))
	invoicePage(client, inv.ID).AssertProp("invoice.display_status", "overdue")
	publicInvoice(guest, token).AssertProp("invoice.display_status", "overdue")
}

func TestARecurringInvoiceIsIssuedOnTheAccountsLocalDay(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04", "due": 10}))

	client.TravelTo(moment(t, "2026-12-03T22:30:00Z"))
	client.Command("invoices:issue-recurring").AssertSuccessful()
	client.AssertDatabaseCount("invoices", 0)

	client.TravelTo(moment(t, "2026-12-03T23:30:00Z"))
	client.Command("invoices:issue-recurring").AssertSuccessful()
	issued := issuedFrom(t, client, g.ID)
	if len(issued) != 1 || issued[0].IssuedOn.String() != "2026-12-04" || issued[0].DueOn.String() != "2026-12-14" {
		t.Fatalf("issued %v", issuedDays(issued))
	}
}
