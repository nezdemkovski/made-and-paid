package documents

import (
	"testing"

	"app/support/tax/decimal"
)

func TestPaymentMatch(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		amount, limit  string
		match, covered bool
	}{
		{"-100", "0", true, true}, {"-98.01", "1.99", true, true}, {"98.01", "0", false, false}, {"98", "1.99", false, false}, {"102", "1.99", false, true},
		{"99.50", "0.50", true, true}, {"99.49", "0.50", false, false},
	} {
		p := PaymentMatch{Amount: decimal.MustParse(tc.amount), Remaining: decimal.Int(100), AdjustmentLimit: decimal.MustParse(tc.limit)}
		if p.Matches() != tc.match || p.Covers() != tc.covered {
			t.Errorf("%+v got %v %v", tc, p.Matches(), p.Covers())
		}
	}
}

func TestIncomingPaymentMatches(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		amount, limit string
		match, cover  bool
	}{
		{"100", "0", true, true},
		{"101.99", "1.99", true, true},
		{"98.01", "1.99", true, true},
		{"97.99", "1.99", false, false},
	} {
		p := PaymentMatch{Amount: decimal.MustParse(tc.amount), Remaining: decimal.Int(100), AdjustmentLimit: decimal.MustParse(tc.limit)}
		if p.Matches() != tc.match || p.Covers() != tc.cover {
			t.Errorf("%s: match %t, covered %t", tc.amount, p.Matches(), p.Covers())
		}
	}
}
