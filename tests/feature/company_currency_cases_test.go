package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

func TestCompanyCurrencyInDocumentsPaymentsAndReports(t *testing.T) {
	for _, tc := range []struct {
		country, currency, rate, tax, gross, netLocal, taxLocal, grossLocal string
	}{
		{"CZ", "CZK", "1", "21", "242.00", "200.00", "42.00", "242.00"},
		{"DE", "EUR", "1", "19", "238.00", "200.00", "38.00", "238.00"},
		{"US", "USD", "1", "8.875", "217.75", "200.00", "17.75", "217.75"},
		{"SK", "EUR", "1", "23", "246.00", "200.00", "46.00", "246.00"},
		{"GB", "GBP", "1", "20", "240.00", "200.00", "40.00", "240.00"},
		{"SK", "CZK", "0.04", "23", "246.00", "8.00", "1.84", "9.84"},
		{"GB", "EUR", "0.8", "20", "240.00", "160.00", "32.00", "192.00"},
		{"CZ", "EUR", "25", "21", "242.00", "5000.00", "1050.00", "6050.00"},
		{"DE", "USD", "0.9", "19", "238.00", "180.00", "34.20", "214.20"},
		{"US", "EUR", "1.2", "8.875", "217.75", "240.00", "21.30", "261.30"},
	} {
		t.Run(tc.country+"-"+tc.currency, func(t *testing.T) {
			s := newInvoicesAPI(t)
			companyIn(t, s.web, s.account, tc.country)
			saveCompany(t, s.web, map[string]any{"country": tc.country, "vat_no": nil, "registration_no": nil})
			bank := newBankAccount(s.web, tc.currency)
			fx := httpclienttest.New(s.guest)
			form := map[string]any{"currency": tc.currency, "exchange_rate": tc.rate, "lines": []any{line("Service", "2", "100", tc.tax)}}
			inv := s.create(t, form)
			exp := apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, form))
			for _, path := range []string{s.on(inv.ID, ""), s.path("/expenses/" + itoa(exp.ID))} {
				s.api.Get(path).AssertOK().AssertJSONPath("total", tc.gross).AssertJSONPath("total_local", tc.grossLocal)
				payment := map[string]any{"amount": tc.gross, "bank_account_id": bank.ID, "paid_on": "2026-11-03"}
				if tc.country == "CZ" && tc.currency != "CZK" {
					payment["local_amount"] = tc.grossLocal
				}
				s.api.PostJSON(path+"/payments", payment).AssertCreated()
				s.api.Get(path).AssertOK().AssertJSONPath("status", "paid")
			}
			for _, basis := range []string{"issued", "paid"} {
				for view, want := range map[string]string{"with_vat": tc.grossLocal, "without_vat": tc.netLocal, "vat_only": tc.taxLocal} {
					reportPage(s.web, "?year=2026&basis="+basis+"&vat="+view).AssertProp("report.totals.income", want).AssertProp("report.totals.expenses", want)
				}
			}
			fx.AssertNothingSent()
		})
	}
}
