package feature_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/support/documents"
	"app/support/tax"
	"app/support/tax/country"
)

type austrianProfile struct{}

func (austrianProfile) Code() string { return "AT" }
func (austrianProfile) Profile() country.Profile {
	return country.Profile{Capabilities: country.Capabilities{MonthlyExchangeRates: true}}
}

type austrianRates struct{ austrianProfile }

func (austrianRates) ExchangeRateSource() string { return "Testbank" }
func (austrianRates) MonthlyRate(ctx context.Context, day date.Date, local, foreign string) (num.Amount, error) {
	if local != "EUR" || foreign != "USD" || day.Year != 2026 || day.After(models.Today(ctx)) {
		return num.Amount{}, country.ErrNoExchangeRate
	}
	switch day.Month {
	case time.January:
		return num.MakeAmount(81234567, 8), nil
	case time.February:
		return num.MakeAmount(93, 2), nil
	}
	return num.Amount{}, country.ErrNoExchangeRate
}

func withRateProvider(t *testing.T, issuer country.Country) {
	t.Helper()
	original := documents.Registry
	t.Cleanup(func() { documents.Registry = original })
	registry := tax.NewRegistry()
	registry.Register(issuer)
	documents.Registry = func() *country.Registry { return registry }
}

func TestDocumentRatesFollowTheIssuerAcrossDateChanges(t *testing.T) {
	withRateProvider(t, austrianProfile{})
	s := newInvoicesAPI(t)
	companyIn(t, s.web, s.account, "AT")
	lookup := map[string]any{"rate_currency": "USD", "rate_date": "2026-01-31"}
	lookUpOnForm(s.web, "/invoices/create", "exchangeRate", lookup).AssertProp("exchangeRate.rate", nil)
	s.web.Get("/settings/exchange-rates").AssertOK().AssertProp("account.capabilities.monthlyExchangeRates", false).AssertPropMissing("account.capabilities.exchangeRateSource")

	withRateProvider(t, austrianRates{})
	s.web.Get("/settings/exchange-rates").AssertOK().AssertProp("account.capabilities.monthlyExchangeRates", true).AssertProp("account.capabilities.exchangeRateSource", "Testbank")
	lookUpOnForm(s.web, "/invoices/create", "exchangeRate", lookup).AssertProp("exchangeRate.rate", "0.81234567")
	inv := s.create(t, map[string]any{"currency": "USD", "issued_on": "2026-03-03", "taxable_fulfillment_due": "2026-01-31", "lines": []any{line("Goods", "1", "100", "0")}})
	path := s.on(inv.ID, "")
	check := func(on, rate, total string) {
		t.Helper()
		s.web.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "taxable_fulfillment_due": on, "exchange_rate": rate, "total_local": total})
	}
	check("2026-01-31", "0.81234567", "81.23")
	assertAPIError(s.api.PatchJSON(path, map[string]any{"exchange_rate": "0.81234568"}), http.StatusBadRequest, "INVALID_EXCHANGE_RATE")
	check("2026-01-31", "0.81234567", "81.23")
	s.api.PatchJSON(path, map[string]any{"taxable_fulfillment_due": "2026-02-01"}).AssertOK()
	check("2026-02-01", "0.93", "93.00")
	s.api.PatchJSON(path, map[string]any{"taxable_fulfillment_due": "2026-02-02", "exchange_rate": "0.86"}).AssertOK()
	s.api.PatchJSON(path, map[string]any{"note": "Keep the agreed rate"}).AssertOK()
	check("2026-02-02", "0.86", "86.00")
	submit(t, s.web, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "USD", "rate": "0.91", "valid_from": "2026-02-03", "valid_until": "2026-02-04"}).AssertRedirect("/settings/exchange-rates")
	s.api.PatchJSON(path, map[string]any{"taxable_fulfillment_due": "2026-02-03"}).AssertOK()
	check("2026-02-03", "0.91", "91.00")
	assertAPIError(s.api.PatchJSON(path, map[string]any{"taxable_fulfillment_due": "2026-03-01"}), http.StatusBadRequest, "DOCUMENT_EXCHANGE_RATE_REQUIRED")
	check("2026-02-03", "0.91", "91.00")
}

func TestRecurringDocumentsUseTheIssuersMonthlyRate(t *testing.T) {
	withRateProvider(t, austrianRates{})
	c, account := ownerClient(t)
	companyIn(t, c, account, "AT")
	c.TravelTo(day(t, "2026-01-30"))
	buyer := asseco(t, c)
	g := saveGenerator(t, c, recurringForm(buyer.ID, map[string]any{"start_on": "2026-02-01", "currency": "USD", "exchange_rate": "0.80", "lines": []any{line("Fee", "1", "100", "0")}}))
	c.TravelTo(day(t, "2026-02-02"))
	c.Command("invoices:issue-recurring").AssertSuccessful()
	c.AssertDatabaseHas("invoices", db.Values{"generator_id": g.ID, "exchange_rate": "0.93", "total_local": "93.00"})
}

func TestManualRateSurvivesADateChangeWithoutAProvider(t *testing.T) {
	s := newInvoicesAPI(t)
	companyIn(t, s.web, s.account, "US")
	inv := s.create(t, map[string]any{"currency": "EUR", "exchange_rate": "1.09", "issued_on": "2026-01-31", "lines": []any{line("Goods", "1", "100", "0")}})
	s.api.PatchJSON(s.on(inv.ID, ""), map[string]any{"taxable_fulfillment_due": "2026-02-01"}).AssertOK()
	s.web.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "taxable_fulfillment_due": "2026-02-01", "exchange_rate": "1.09", "total_local": "109.00"})
}
