package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDocumentListsOnlyLoadRowsWhenRequested(t *testing.T) {
	var reads tests.QueryCounter
	client := tests.New(t, &reads)
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	client.TravelTo(day(t, "2026-12-03"))
	contact := asseco(t, client)
	invoice := issue(t, client, invoiceForm(contact.ID, nil))
	estimate := offer(t, client, estimateForm(contact.ID, nil))
	expense := record(t, client, expenseForm(contact.ID, nil))

	for _, list := range []struct {
		table string
		id    int64
		tags  string
	}{
		{"invoices", invoice.ID, "invoice_tag"},
		{"estimates", estimate.ID, "estimate_tag"},
		{"expenses", expense.ID, "expense_tag"},
	} {
		page := asInertia(client).Get("/"+list.table+"?filter=unknown&selected[]="+itoa(list.id)).AssertOK().
			AssertProp(list.table+".data.0.id", list.id).AssertDeferred("facets").
			AssertJSONPath("liveProps."+list.table+".listeners.0.channel.name", "accounts."+itoa(account.ID))
		page.ReloadOnly(list.table).AssertProp(list.table+".data.0.id", list.id)

		documents := reads.CountFrom(list.table)
		page.ReloadOnly("filters").AssertProp("filters.filter", "all").AssertPropMissing(list.table)
		if reads.CountFrom(list.table) != documents {
			t.Errorf("loading filters read %s", list.table)
		}

		tags := reads.CountFrom(list.tags)
		page.LoadDeferredProps().AssertPropMissing(list.table).AssertProp("facets.contacts.0.id", contact.ID)
		if reads.CountFrom(list.tags) != tags {
			t.Errorf("loading deferred props for %s fetched row tags", list.table)
		}

		if list.table != "estimates" {
			documents = reads.CountFrom(list.table)
			page.ReloadOnly("selection").AssertPropMissing(list.table).AssertProp("selection.total", 1)
			if got := reads.CountFrom(list.table) - documents; got != 1 {
				t.Errorf("summing selected %s took %d reads, want 1", list.table, got)
			}
		}
	}
}
