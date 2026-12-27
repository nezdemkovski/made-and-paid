package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
)

func TestGermanMonthlyRateUsesSupplyMonthAndPreservesThePublishedQuote(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-24"))
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Seller", "country": "DE", "vat_mode": "vat_payer", "vat_no": "DE123456788"}).AssertRedirect("/dashboard")
	buyer := addContact(t, client, map[string]any{"country": "DE", "name": "Buyer"})
	for _, tc := range []struct{ day, price string }{
		{"2026-01-31", "117380"},
		{"2026-02-01", "118240"},
		{"2026-11-30", "110640"},
	} {
		form := invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "taxable_fulfillment_due": tc.day, "currency": "USD", "lines": []any{line("Goods", "1", tc.price, "19")}})
		issued(t, client, form).AssertProp("invoice.subtotal_local", "100000.00").AssertProp("invoice.vat_total_local", "19000.00").AssertProp("invoice.total_local", "119000.00")
	}

	for _, tc := range []struct{ price, want string }{
		{"15.12", "0.62"}, {"15.13", "0.63"}, {"15.14", "0.63"}, {"302600015.13", "12500000.63"},
	} {
		form := invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "taxable_fulfillment_due": "2026-06-30", "currency": "CZK", "lines": []any{line("Goods", "1", tc.price, "19")}})
		issued(t, client, form).AssertProp("invoice.subtotal_local", tc.want)
	}
	const january = "0.8519338899301414"
	lookUpOnForm(client, "/invoices/create", "exchangeRate", map[string]any{"rate_currency": "USD", "rate_date": "2026-01-31"}).AssertProp("exchangeRate.rate", january)
	form := invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "currency": "USD", "lines": []any{line("Goods", "1", "117380", "19")}})
	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", form).AssertRedirectBackWithErrors("exchange_rate")
	client.AssertDatabaseCount("invoices", 7)
	form["taxable_fulfillment_due"] = "2026-01-31"
	form["exchange_rate"] = january
	inv := issue(t, client, form)
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "exchange_rate": january})
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-12-03", "amount": "58690", "local_amount": "50000.00"})
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "remaining_local": "69000.00"})
	form["exchange_rate"] = "0.851934"
	issued(t, client, form).AssertProp("invoice.subtotal_local", "100000.01")
	delete(form, "exchange_rate")
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "USD", "rate": "0.9"}).AssertRedirect("/settings/exchange-rates")
	issued(t, client, form).AssertProp("invoice.subtotal_local", "105642.00")
}

func TestGermanMonthlyQuoteWaitsForPublication(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-01-31"))
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Seller", "country": "DE"}).AssertRedirect("/dashboard")
	query := map[string]any{"rate_currency": "USD", "rate_date": "2026-01-01"}
	lookUpOnForm(client, "/invoices/create", "exchangeRate", query).AssertProp("exchangeRate.rate", nil)
	client.TravelTo(day(t, "2026-02-01"))
	lookUpOnForm(client, "/invoices/create", "exchangeRate", query).AssertProp("exchangeRate.rate", nil)
	client.TravelTo(day(t, "2026-02-02"))
	lookUpOnForm(client, "/invoices/create", "exchangeRate", query).AssertProp("exchangeRate.rate", "0.8519338899301414")
}
