package inventory

import "testing"

func TestPurchaseValuePreservesReceiptCosts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ qty, want string }{
		{"1", "1.51"},
		{"130", "130.51"},
		{"3000000", "3000000.51"},
	} {
		v := Value(Options{Moves: []Move{
			{ID: 1, Quantity: q(tc.qty), Price: m("1.00")},
			{ID: 2, Quantity: q("0.500"), Price: m("1.01")},
		}})
		if v.PurchaseValue == nil || v.PurchaseValue.String() != tc.want {
			t.Errorf("%s at 1.00 and 0.500 at 1.01: got %v, want %s", tc.qty, v.PurchaseValue, tc.want)
		}
	}
}
