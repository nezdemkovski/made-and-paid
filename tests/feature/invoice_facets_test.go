package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestInvoiceSearchSharesMatchesAcrossMenuCounts(t *testing.T) {
	var reads tests.QueryCounter
	client := tests.New(t, &reads)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Studio")
	client = client.ActingAs(&user)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	other := addContact(t, client, map[string]any{"name": "Other"})
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"note": "Matched", "tags": []string{"web", "app"}, "payment_method": "cash"}))
	issue(t, client, invoiceForm(other.ID, map[string]any{"note": "Matched", "tags": []string{"web"}, "currency": "EUR", "exchange_rate": "25"}))
	issue(t, client, invoiceForm(other.ID, map[string]any{"note": "Excluded", "tags": []string{"app"}}))

	page := client.Get("/invoices?q=Matched")
	before := reads.CountFrom("invoices")
	result := page.ReloadOnly("tabs", "facets").
		AssertProp("tabs.all.count", 2).
		AssertProp("facets.contacts.0.id", buyer.ID).
		AssertProp("facets.currencies.0.count", 1).
		AssertProp("facets.tags.0.name", "app").AssertProp("facets.tags.0.count", 1).
		AssertProp("facets.tags.1.name", "web").AssertProp("facets.tags.1.count", 2)
	if n := reads.CountFrom("invoices") - before; n > 2 {
		t.Fatalf("invoice search made %d reads for tabs and facets, want at most two", n)
	}
	client.Get("/invoices?q=Matched&contact_id="+itoa(buyer.ID)+"&currency=EUR").ReloadOnly("facets").
		AssertProp("facets.contacts.0.id", other.ID).AssertProp("facets.contacts.0.count", 1).
		AssertProp("facets.contacts.1.id", buyer.ID).AssertProp("facets.contacts.1.count", 0).
		AssertProp("facets.currencies.0.code", "CZK").AssertProp("facets.currencies.0.count", 1).
		AssertProp("facets.tags", []any{}).AssertProp("facets.countries", []any{})
	appTag := result.Prop[int64]("facets.tags.0.id")
	client.Get("/invoices?q=Matched&tag_ids[]="+itoa(appTag)+"&payment_methods[]=bank").ReloadOnly("facets").
		AssertProp("facets.tags.0.name", "web").AssertProp("facets.tags.0.count", 1).
		AssertProp("facets.payment_methods", []any{map[string]any{"value": "cash", "count": 1}}).
		AssertProp("facets.contacts", []any{}).AssertProp("facets.statuses.0.count", 0)
}
