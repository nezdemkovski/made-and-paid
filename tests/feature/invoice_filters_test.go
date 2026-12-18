package feature_test

import (
	"net/http"
	"slices"
	"testing"
)

func TestTheInvoiceListFiltersByCurrencyAndPeriodAndCountsEachMenu(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	other := addContact(t, client, map[string]any{"name": "Jiný odběratel"})
	form := func(contactID int64, fields map[string]any) map[string]any {
		fields["lines"] = []any{line("Služba", "1", "1000", "0")}
		return invoiceForm(contactID, fields)
	}
	issue(t, client, form(buyer.ID, map[string]any{"issued_on": "2026-12-01", "tags": []string{"web"}}))
	issue(t, client, form(buyer.ID, map[string]any{"issued_on": "2026-11-10", "currency": "EUR", "exchange_rate": "25"}))
	issue(t, client, form(other.ID, map[string]any{"issued_on": "2026-08-20", "tags": []string{"web"}}))
	issue(t, client, form(other.ID, map[string]any{"issued_on": "2025-12-20"}))

	invoiceList(client, "?currency=EUR").AssertProp("invoices.total", 1).AssertProp("filters.currencies", []string{"EUR"}).
		AssertProp("periodOptions.3", map[string]any{"value": "last_quarter", "from": "2026-07-01", "to": "2026-09-30"})
	invoiceList(client, "?period=this_month").AssertProp("invoices.total", 1)
	invoiceList(client, "?period=this_quarter").AssertProp("invoices.total", 2)
	invoiceList(client, "?period=last_year").AssertProp("invoices.total", 1)
	invoiceList(client, "?period=this_year&contact_id="+itoa(other.ID)).AssertProp("invoices.total", 1)

	invoiceList(client, "?contact_id="+itoa(buyer.ID)).AssertDeferred("facets").LoadDeferredProps().
		AssertProp("facets.contacts.0.name", "Asseco Central Europe, a.s.").AssertProp("facets.contacts.0.count", 2).
		AssertProp("facets.contacts.1.name", "Jiný odběratel").AssertProp("facets.contacts.1.count", 2).
		AssertProp("facets.currencies.0.code", "CZK").AssertProp("facets.currencies.0.count", 1).
		AssertProp("facets.currencies.1.code", "EUR").AssertProp("facets.currencies.1.count", 1).
		AssertProp("facets.tags.0.name", "web").AssertProp("facets.tags.0.count", 1)

	invoiceList(client, "?period=yesterday&currency=XYZ").AssertProp("invoices.total", 4)
}

func TestTheInvoiceListTakesSeveralClientsTagsAndTheMoreFilters(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	other := addContact(t, client, map[string]any{"name": "Jiný odběratel"})
	german := addContact(t, client, map[string]any{"name": "Parita GmbH", "country": "DE", "vat_no": "DE123456788", "street": "Main 1", "city": "Berlin", "zip": "10115"})
	form := func(contactID int64, price string, fields map[string]any) map[string]any {
		fields["lines"] = []any{line("Služba", "1", price, "0")}
		if fields["issued_on"] == nil {
			fields["issued_on"] = "2026-12-01"
		}
		return invoiceForm(contactID, fields)
	}
	small := issue(t, client, form(buyer.ID, "5000", map[string]any{"tags": []string{"web"}}))
	big := issue(t, client, form(other.ID, "150000", map[string]any{"tags": []string{"hosting"}, "payment_method": "cash"}))
	overdue := issue(t, client, form(german.ID, "20000", map[string]any{"issued_on": "2026-10-01", "due": 14}))
	onInvoice(t, client, http.MethodPost, small.ID, "/payments", map[string]any{"paid_on": "2026-12-02", "amount": "4000", "mark_as_paid": true})
	onInvoice(t, client, http.MethodPost, big.ID, "/lock", nil)

	ids := func(q string) []int64 {
		page := invoiceList(client, q)
		var found []int64
		for _, i := range page.Prop[[]struct {
			ID int64 `json:"id"`
		}]("invoices.data") {
			found = append(found, i.ID)
		}
		return found
	}
	same := func(q string, want ...int64) {
		t.Helper()
		if got := ids(q); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", q, got, want)
		}
	}

	same("?contact_ids[]="+itoa(buyer.ID)+"&contact_ids[]="+itoa(other.ID)+"&sort=number&order=asc", small.ID, big.ID)
	same("?contact_id="+itoa(buyer.ID)+"&contact_ids[]="+itoa(other.ID)+"&sort=number&order=asc", small.ID, big.ID)
	tags := invoiceList(client, "").Prop[[]struct {
		ID int64 `json:"id"`
	}]("tags")
	same("?tag_ids[]="+itoa(tags[0].ID)+"&tag_ids[]="+itoa(tags[1].ID)+"&sort=number&order=asc", small.ID, big.ID)
	same("?statuses[]=overdue", overdue.ID)
	same("?statuses[]=paid&statuses[]=overdue&sort=number&order=asc", small.ID, overdue.ID)
	same("?amount_from=100000", big.ID)
	same("?amount_from=10000&amount_to=100000", overdue.ID)
	same("?payment_methods[]=cash", big.ID)
	same("?countries[]=DE", overdue.ID)
	same("?currencies[]=CZK&currencies[]=EUR&sort=number&order=asc", small.ID, big.ID, overdue.ID)
	same("?paid_amount=less", small.ID)
	same("?lock=locked", big.ID)
	same("?documents[]=proforma")

	invoiceList(client, "?statuses[]=overdue").AssertProp("moreOptions.locks", []string{"unlocked", "locked"}).
		LoadDeferredProps().
		AssertProp("facets.statuses.2", map[string]any{"value": "overdue", "count": 1}).
		AssertProp("facets.statuses.3", map[string]any{"value": "paid", "count": 1}).
		AssertProp("facets.countries", []any{map[string]any{"value": "DE", "count": 1}}).
		AssertProp("facets.payment_methods", []any{map[string]any{"value": "bank", "count": 1}}).
		AssertProp("tabs.all.count", 1)
	invoiceList(client, "?countries[]=DE").LoadDeferredProps().
		AssertProp("facets.countries.0", map[string]any{"value": "CZ", "count": 2}).
		AssertProp("facets.countries.1", map[string]any{"value": "DE", "count": 1})
}

func TestTheInvoiceListSumsTheSelectedRows(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	one := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Služba", "1", "1000", "0")}}))
	euro := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "25", "lines": []any{line("Služba", "1", "100", "0")}}))
	issue(t, client, invoiceForm(buyer.ID, nil))
	foreign := stranger(client)
	alien := issue(t, foreign, invoiceForm(addContact(t, foreign, map[string]any{"name": "Cizí"}).ID, nil))

	client.Get("/invoices?selected[]="+itoa(one.ID)+"&selected[]="+itoa(euro.ID)+"&selected[]="+itoa(alien.ID)).
		ReloadOnly("selection").AssertProp("selection", map[string]any{"total": 2, "amount": "3500.00"})
	client.Get("/invoices").AssertPropMissing("selection")
}
