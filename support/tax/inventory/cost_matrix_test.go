package inventory

import "testing"

func TestIssuesUseAllocatedAcquisitionCostsRegardlessOfRetailPrice(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ first, second, unit, remaining string }{
		{"100", "130", "110.00", "220.00"},
		{"110", "140", "120.00", "240.00"},
		{"100", "160", "120.00", "240.00"},
	} {
		for _, price := range []string{"90", "110", "150"} {
			moves := []Move{
				{ID: 1, Quantity: q("2"), Price: m(tc.first)},
				{ID: 2, Quantity: q("1"), Price: m(tc.second)},
				{ID: 3, Quantity: q("-1"), Price: m(price)},
			}
			got := Value(Options{RetailPrice: m(price), Moves: moves})
			if got.AverageCost == nil || got.PurchaseValue == nil || got.AverageCost.String() != tc.unit || got.PurchaseValue.String() != tc.remaining {
				t.Errorf("costs %s and %s, retail %s: %+v", tc.first, tc.second, price, got)
			}
		}
	}
}
