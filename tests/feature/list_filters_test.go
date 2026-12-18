package feature_test

import (
	"net/http"
	"slices"
	"testing"

	"go.laravel.com/webtest"
)

func listIDs(page *webtest.Response, prop string) []int64 {
	var ids []int64
	for _, row := range page.Prop[[]struct {
		ID int64 `json:"id"`
	}](prop) {
		ids = append(ids, row.ID)
	}
	return ids
}

func TestTheEstimateListTakesTheSharedFilters(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	german := addContact(t, client, map[string]any{"name": "Parita GmbH", "country": "DE", "vat_no": "DE123456788", "street": "Main 1", "city": "Berlin", "zip": "10115"})
	small := offer(t, client, estimateForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "lines": []any{line("Logo", "1", "5000", "0")}}))
	big := offer(t, client, estimateForm(german.ID, map[string]any{"issued_on": "2026-12-02", "lines": []any{line("Web", "1", "150000", "0")}}))

	same := func(q string, want ...int64) {
		t.Helper()
		if got := listIDs(estimateList(client, q), "estimates.data"); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", q, got, want)
		}
	}
	same("?countries[]=DE", big.ID)
	same("?amount_to=10000", small.ID)
	same("?contact_ids[]="+itoa(buyer.ID)+"&contact_ids[]="+itoa(german.ID), big.ID, small.ID)
	same("?statuses[]=open&period=this_month", big.ID, small.ID)
	same("?attachment=with")

	estimateList(client, "").AssertProp("moreOptions.attachments", []string{"with", "without"}).
		AssertPropMissing("moreOptions.payment_methods").LoadDeferredProps().
		AssertProp("facets.countries.0", map[string]any{"value": "CZ", "count": 1}).
		AssertProp("facets.statuses.0", map[string]any{"value": "open", "count": 2})
}

func TestTheExpenseListTakesTheSharedFiltersAndSumsTheSelection(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	rent := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-12-01"}))
	lunch := record(t, client, expenseForm(supplier.ID, map[string]any{
		"issued_on": "2026-12-02", "payment_method": "cash", "document_type": "bill", "tax_deductible": false,
		"lines": []any{line("Oběd", "1", "500", "0")},
	}))
	onExpense(t, client, http.MethodPost, rent.ID, "/lock", nil, "EXPENSE_LOCKED")

	same := func(q string, want ...int64) {
		t.Helper()
		if got := listIDs(expenseList(client, q), "expenses.data"); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", q, got, want)
		}
	}
	same("?payment_methods[]=cash", lunch.ID)
	same("?documents[]=bill", lunch.ID)
	same("?tax_deductible=no", lunch.ID)
	same("?lock=locked", rent.ID)
	same("?amount_from=600", rent.ID)

	expenseList(client, "").LoadDeferredProps().
		AssertProp("facets.payment_methods", []any{map[string]any{"value": "bank", "count": 1}, map[string]any{"value": "cash", "count": 1}})
	client.Get("/expenses?selected[]="+itoa(rent.ID)+"&selected[]="+itoa(lunch.ID)).
		ReloadOnly("selection").AssertProp("selection", map[string]any{"total": 2, "amount": "1500.00"})
}

func TestContactSearchKeepsTheOtherDocumentFilters(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	a := addContact(t, client, map[string]any{"name": "Studio Prague"})
	b := addContact(t, client, map[string]any{"name": "Studio Brno"})
	for _, id := range []int64{a.ID, b.ID} {
		issued := "2026-11-02"
		if id == b.ID {
			issued = "2026-12-01"
		}
		values := map[string]any{"issued_on": issued}
		issue(t, client, invoiceForm(id, values))
		offer(t, client, estimateForm(id, values))
		record(t, client, expenseForm(id, values))
	}
	foreign, _ := strangerWithAccount(client.NewBrowser())
	other := addContact(t, foreign, map[string]any{"name": "Studio Foreign"})
	for _, path := range []string{"/invoices", "/estimates", "/expenses"} {
		query := "?date_from=2026-12-01"
		if path == "/expenses" {
			query = "?month=2026-12"
		}
		client.Get(path+query+"&contact_id="+itoa(a.ID)+"&contact_query=studio").AssertOK().ReloadOnly("contactMatches").
			AssertProp("contactMatches.contacts.0.id", b.ID).AssertProp("contactMatches.contacts.0.count", 1).AssertPropCount("contactMatches.contacts", 1).AssertPropMissing("facets")
		client.Get(path+query+"&contact_ids[]="+itoa(a.ID)+"&contact_ids[]="+itoa(other.ID)).AssertOK().LoadDeferredProps().
			AssertProp("facets.contacts.0.id", b.ID).AssertProp("facets.contacts.1.name", "Studio Prague").AssertProp("facets.contacts.1.count", 0).AssertPropCount("facets.contacts", 2)
		client.Get(path+"?contact_id="+itoa(a.ID)).AssertOK().LoadDeferredProps().AssertProp("facets.contacts.0.id", a.ID)
	}
}
