package reports

import (
	"fmt"
	"testing"
)

func TestFullyPaidServiceReconcilesToUnrecoverableVAT(t *testing.T) {
	t.Parallel()
	for _, sign := range []string{"", "-"} {
		cost := SelfAssessedCost{UnrecoverableVAT: m(sign + "0.21").Amount, DocumentTotal: m(sign + "1.00").Amount}
		for cents := 1; cents < 100; cents++ {
			first := m(fmt.Sprintf("%s0.%02d", sign, cents))
			last := m(fmt.Sprintf("%s0.%02d", sign, 100-cents))
			got := cost.ShareAfter(m("0"), first).Plus(cost.ShareAfter(first, last))
			if got.Compare(cost.UnrecoverableVAT) != 0 {
				t.Errorf("payments %s and %s allocate %s, want %s", first, last, got, cost.UnrecoverableVAT)
			}
		}
	}
}

func TestOverpaymentAndItsRefundDoNotIncreaseTaxCost(t *testing.T) {
	cost := SelfAssessedCost{UnrecoverableVAT: m("0.21").Amount, DocumentTotal: m("1").Amount}
	for _, tc := range []struct{ before, paid, want string }{
		{"0.50", "1.00", "0.10"}, {"1.50", "-0.50", "0.00"}, {"1", "-1.10", "-0.21"},
	} {
		if got := s(cost.ShareAfter(m(tc.before), m(tc.paid))); got != tc.want {
			t.Errorf("%s after %s: got %s want %s", tc.paid, tc.before, got, tc.want)
		}
	}
}
