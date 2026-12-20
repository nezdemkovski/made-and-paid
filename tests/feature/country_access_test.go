package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
)

func TestCountryFeaturesRequireTheCompanyCountry(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	for _, path := range []string{"/settings/taxes", "/settings/taxes/profile", "/vat-statements", "/settings/vat-filing-profile", "/reports/vat-threshold", "/settings/eet", "/settings/eet/edit", "/bank/eet-sales"} {
		assertErrorPage(client.Get(path), http.StatusUnprocessableEntity)
	}
	for _, path := range []string{"/settings/taxes/profile", "/settings/taxes/2026/deductions", "/settings/vat-filing-profile", "/settings/eet"} {
		assertFlashedError(submit(t, client, http.MethodPut, path, map[string]any{}), "COUNTRY_UNSUPPORTED")
	}
	assertFlashedError(submit(t, client, http.MethodPut, "/reports/vat-threshold", map[string]any{"year": 2026, "amount": "28", "note": "Unsupported"}), "COUNTRY_UNSUPPORTED")
	client.AssertDatabaseMissing("vat_turnover_adjustments", db.Values{"account_id": account.ID})
	client.AssertDatabaseMissing("eet_settings", db.Values{"account_id": account.ID})
	client.AssertDatabaseMissing("tax_years", db.Values{"account_id": account.ID})
	client.Get("/reports").AssertOK().AssertPropMissing("report.turnover")
	client.Get("/settings/exchange-rates").AssertOK()
	client.Get("/settings/notifications").AssertOK().AssertProp("settings.categories.2.groups.0.group", "emails")
	assertFlashedError(submit(t, client, http.MethodPut, "/settings/notifications", map[string]any{"group": "vat_turnover", "email": true}), "COUNTRY_UNSUPPORTED")
	assertFlashedError(submit(t, client, http.MethodPatch, "/settings/reports", map[string]any{"vat_turnover_limit": "42"}), "COUNTRY_UNSUPPORTED")
	client.Get("/exports/create").AssertOK().AssertProp("options.formats", []any{"pdf", "zip", "xlsx", "csv", "xrechnung.zip", "ubl.zip", "xml"})
	client.Get("/exports/create?kind=expenses").AssertOK().AssertProp("options.formats", []any{"zip", "xlsx", "csv", "xml"})
	assertFlashedError(submit(t, client, http.MethodPost, "/exports", map[string]any{"kind": "invoices", "format": "isdoc.zip"}), "EXPORT_FORMAT_INVALID")
}

func TestPublicInvoiceExportsUseTheIssuersCountry(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	buyer := addContact(t, client, map[string]any{"name": "Buyer", "country": "CZ"})
	invoice := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", "100", "0")}}))
	path := "/public/invoices/" + invoice.Token
	visitor, _ := strangerWithAccount(client.NewBrowser())
	visitor.Get(path).AssertOK().AssertProp("issuerCapabilities.invoiceFormats", []any{"xrechnung", "zugferd", "peppol-ubl"}).AssertProp("issuerCapabilities.readableFormat", "xrechnung").AssertProp("issuerCapabilities.automaticPaymentReference", false).AssertProp("paymentCode", nil)
	visitor.Get(path + "/exports/isdoc").AssertNotFound()
	client.Get("/invoices/" + itoa(invoice.ID) + "/exports/isdoc").AssertNotFound()
}

func TestQueuedAndScheduledEetWorkRechecksTheCompanyCountry(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	inv := eetInvoice(t, s, nil)
	verified := len(s.eet.Sent())
	companyIn(t, s.client, s.account, "DE")
	s.client.Get("/bank").AssertOK().AssertProp("eetConfigured", false)
	sendQueued(t, s)
	s.client.Command("eet:send-sales").AssertSuccessful()
	s.client.TravelTo(day(t, "2026-12-12"))
	s.client.Command("todos:scan").AssertSuccessful()
	s.client.AssertDatabaseMissing("todos", db.Values{"invoice_id": inv.ID, "kind": "eet_sale_unsent"})
	if len(s.eet.Sent()) != verified {
		t.Fatal("EET received a sale from a foreign company")
	}
}
