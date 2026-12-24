package reports

import "testing"

func TestSelfAssessedCostUsesTheSignedPaymentAndRoundsEachShare(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ vat, total, paid, want string }{
		{"105", "1000", "400", "42.00"},
		{"105", "1000", "-400", "-42.00"},
		{"0.21", "1", "0.50", "0.11"},
		{"0.21", "1", "-0.50", "-0.11"},
		{"105", "0", "400", "0.00"},
	} {
		cost := SelfAssessedCost{UnrecoverableVAT: m(tc.vat).Amount, DocumentTotal: m(tc.total).Amount}
		if got := s(cost.Share(m(tc.paid))); got != tc.want {
			t.Errorf("%s VAT on %s paid against %s: got %s, want %s", tc.vat, tc.paid, tc.total, got, tc.want)
		}
	}
}
