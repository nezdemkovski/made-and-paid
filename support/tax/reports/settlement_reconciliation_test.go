package reports

import (
	"fmt"
	"testing"
)

func TestFullyPaidServiceReconcilesToUnrecoverableVAT(t *testing.T) {
	t.Parallel()
	for _, sign := range []string{"", "-"} {
		cost := PaymentCost{Cost: m(sign + "0.21"), DocumentTotal: m(sign + "1.00").Amount}
		for cents := 1; cents < 100; cents++ {
			first := m(fmt.Sprintf("%s0.%02d", sign, cents))
			last := m(fmt.Sprintf("%s0.%02d", sign, 100-cents))
			got := cost.ShareAfter(m("0").Amount, first.Amount).Plus(cost.ShareAfter(first.Amount, last.Amount))
			if got.Compare(cost.Cost.Amount) != 0 {
				t.Errorf("payments %s and %s allocate %s, want %s", first, last, got, cost.Cost.Amount)
			}
		}
	}
}

func TestOverpaymentAndItsRefundDoNotIncreaseTaxCost(t *testing.T) {
	cost := PaymentCost{Cost: m("0.21"), DocumentTotal: m("1").Amount}
	for _, tc := range []struct{ before, paid, want string }{
		{"0.50", "1.00", "0.10"}, {"1.50", "-0.50", "0.00"}, {"1", "-1.10", "-0.21"},
	} {
		if got := s(cost.ShareAfter(m(tc.before).Amount, m(tc.paid).Amount)); got != tc.want {
			t.Errorf("%s after %s: got %s want %s", tc.paid, tc.before, got, tc.want)
		}
	}
}
