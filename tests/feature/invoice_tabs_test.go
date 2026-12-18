package feature_test

import (
	"net/http"
	"testing"
)

func TestTheInvoiceTabsCountAndSumEachStatusInItsOwnTimeFrame(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	other := addContact(t, client, map[string]any{"name": "Jiný odběratel"})
	amount := func(price string, overrides map[string]any) map[string]any {
		overrides["lines"] = []any{line("Práce", "1", price, "0")}
		return invoiceForm(buyer.ID, overrides)
	}
	issue(t, client, amount("1000", map[string]any{"issued_on": "2026-11-02"}))
	partly := issue(t, client, amount("500", map[string]any{"issued_on": "2026-12-01"}))
	onInvoice(t, client, http.MethodPost, partly.ID, "/payments", map[string]any{"paid_on": "2026-12-02", "amount": "200"})
	paid := issue(t, client, amount("100", map[string]any{"issued_on": "2026-11-20", "currency": "EUR", "exchange_rate": "25"}))
	onInvoice(t, client, http.MethodPost, paid.ID, "/paid", nil)
	issue(t, client, amount("300", map[string]any{"issued_on": "2025-01-10"}))
	issue(t, client, amount("200", map[string]any{"issued_on": "2026-11-25", "document_type": "proforma"}))
	cancelled := issue(t, client, amount("50", map[string]any{"issued_on": "2026-11-10"}))
	onInvoice(t, client, http.MethodPost, cancelled.ID, "/cancellation", nil)
	issue(t, client, map[string]any{"draft": true, "issued_on": "2026-12-01", "lines": []any{}})
	issue(t, client, invoiceForm(other.ID, map[string]any{"issued_on": "2026-12-02", "lines": []any{line("Služba", "1", "700", "0")}}))

	tab := func(count int, amount string) map[string]any { return map[string]any{"count": count, "amount": amount} }
	all := map[string]any{

		"all":       tab(6, "4950.00"),
		"unpaid":    tab(5, "2500.00"),
		"overdue":   tab(2, "1300.00"),
		"paid":      tab(1, "2500.00"),
		"proforma":  tab(1, "200.00"),
		"cancelled": tab(1, "50.00"),
		"drafts":    tab(1, "0.00"),
	}
	invoiceList(client, "").AssertDeferred("tabs").AssertPropMissing("tabs").LoadDeferredProps().AssertProp("tabs", all)
	invoiceList(client, "?period=last_year").LoadDeferredProps().AssertProp("tabs", all)
	invoiceList(client, "?contact_id="+itoa(other.ID)).LoadDeferredProps().
		AssertProp("tabs.all", tab(1, "700.00")).AssertProp("tabs.unpaid", tab(1, "700.00")).AssertProp("tabs.overdue", tab(0, "0.00"))

	invoiceList(stranger(client), "").LoadDeferredProps().AssertProp("tabs.all", tab(0, "0.00"))
}
