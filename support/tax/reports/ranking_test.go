package reports

import (
	"testing"

	"github.com/invopop/gobl/currency"
)

func TestCustomerRankDeductsTheConvertedAdvanceOnce(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ advance, rate, want string }{
		{"0", "1", "1000.00"},
		{"1", "24.495", "975.50"},
		{"3", "24.495", "926.51"},
		{"-1", "24.495", "1024.50"},
	} {
		invoice := RankingInvoice{
			TotalLocal: m("1210").Amount, VATLocal: m("210").Amount,
			Advance: Conversion{Amount: m(tc.advance).Amount, Rate: m(tc.rate).Amount},
		}
		if got := s(invoice.Customer()); got != tc.want {
			t.Errorf("advance %s at %s: got %s, want %s", tc.advance, tc.rate, got, tc.want)
		}
	}
}

func TestDebtorRankUsesThePayableShareOfLocalNet(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		code                             currency.Code
		local, vat, total, payable, want string
	}{
		{currency.CZK, "1210", "210", "3", "1", "333.33"},
		{currency.CZK, "1210", "210", "3", "2", "666.67"},
		{currency.CZK, "1210.01", "210", "2", "1", "500.01"},
		{currency.CZK, "-1210.01", "-210", "-2", "-1", "-500.01"},
		{currency.CZK, "1210", "210", "0", "1", "1000.00"},
		{currency.KWD, "1.001", "0", "2", "1", "0.501"},
		{currency.JPY, "101", "0", "2", "1", "51"},
		{currency.JPY, "100", "0", "201", "1", "0"},
	} {
		invoice := RankingInvoice{
			Currency:   tc.code,
			TotalLocal: m(tc.local).Amount, VATLocal: m(tc.vat).Amount,
			Total: m(tc.total).Amount, Payable: m(tc.payable).Amount,
		}
		if got := invoice.Debtor().Round().String(); got != tc.want {
			t.Errorf("%s payable %s of %s: got %s, want %s", tc.code, tc.payable, tc.total, got, tc.want)
		}
	}
}
