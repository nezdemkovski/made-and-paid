package reports

import (
	"testing"

	"github.com/invopop/gobl/currency"
)

func TestPaymentCostUsesTheSignedPaymentAndRoundsEachShare(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ vat, total, paid, want string }{
		{"105", "1000", "400", "42.00"},
		{"105", "1000", "-400", "-42.00"},
		{"0.21", "1", "0.50", "0.11"},
		{"0.21", "1", "-0.50", "-0.11"},
		{"105", "0", "400", "0.00"},
	} {
		cost := PaymentCost{Cost: m(tc.vat), DocumentTotal: m(tc.total).Amount}
		if got := s(cost.Share(m(tc.paid).Amount)); got != tc.want {
			t.Errorf("%s VAT on %s paid against %s: got %s, want %s", tc.vat, tc.paid, tc.total, got, tc.want)
		}
	}
}

func TestPaymentCostRoundsTheCumulativeShareInTheReportingCurrency(t *testing.T) {
	for _, c := range []struct {
		unit                            currency.Code
		cost, total, before, paid, want string
	}{
		{"CZK", "3.03", "6", "0", "5", "2.53"},
		{"CZK", "3.03", "6", "5", "1", "0.50"},
		{"EUR", "-3.03", "-6", "0", "-5", "-2.53"},
		{"USD", "3.03", "6", "6", "-1", "-0.50"},
		{"KWD", "3.003", "6", "0", "5", "2.503"},
		{"JPY", "3", "6", "0", "5", "3"},
		{"CZK", "3.03", "0", "0", "1", "0.00"},
	} {
		cost := PaymentCost{Cost: m(c.cost).In(c.unit), DocumentTotal: m(c.total).Amount}
		if got := cost.ShareAfter(m(c.before).Amount, m(c.paid).Amount).Amount.String(); got != c.want {
			t.Errorf("%+v: got %s", c, got)
		}
	}
}
