package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/httpclienttest"
)

func TestGermanAdvanceUsesTheReceiptMonthUnlessAFixedRateApplies(t *testing.T) {
	s := newInvoicesAPI(t)
	s.guest.TravelTo(day(t, "2026-12-24"))
	s.api = apiAs(t, s.apiOwner, &s.user)
	companyIn(t, s.web, s.account, "DE")
	saveCompany(t, s.web, map[string]any{"country": "DE", "vat_no": "DE123456788"})
	newBankAccount(s.web, "USD")
	fx := httpclienttest.New(s.guest)
	for _, tc := range []struct {
		fixed, rate, total string
	}{
		{"", "0.9038322487346349", "107.56"},
		{"0.95", "0.950000", "113.05"},
	} {
		p := s.create(t, map[string]any{
			"document_type": "proforma", "proforma_followup": "tax_document", "currency": "USD", "exchange_rate": "0.90",
			"lines": []any{line("Service", "1", "100", "19")},
		})
		if tc.fixed != "" {
			submit(t, s.web, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "USD", "rate": tc.fixed}).AssertRedirect("/settings/exchange-rates")
		}
		paid := s.api.PostJSON(s.on(p.ID, "/payments"), map[string]any{"paid_on": "2026-11-03", "amount": "119", "local_amount": "108.13"}).AssertCreated().JSON[detailView]()
		if len(paid.Payments) != 1 || paid.Payments[0].TaxDocumentID == nil {
			t.Fatal("missing tax document")
		}
		s.api.Get(s.on(*paid.Payments[0].TaxDocumentID, "")).AssertOK().AssertJSONPath("exchange_rate", tc.rate).AssertJSONPath("total_local", tc.total).
			AssertJSONPath("issued_on", "2026-11-03").AssertJSONPath("taxable_fulfillment_due", "2026-11-03").AssertJSONPath("paid_on", "2026-11-03")
	}
	fx.AssertNothingSent()
}
