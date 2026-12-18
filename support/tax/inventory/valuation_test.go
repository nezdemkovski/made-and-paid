package inventory

import "testing"

func TestReceiptAfterNegativeStock(t *testing.T) {
	t.Parallel()
	v := Value(Options{RetailPrice: m("150"), Moves: []Move{
		{ID: 1, Quantity: q("-1"), Price: m("150")},
		{ID: 2, Quantity: q("2"), Price: m("100")},
	}})
	if v.Margins[0].Margin != nil || s(v.AverageCost, v.Margin) != "100.00 33.30" {
		t.Fatalf("unexpected margins or cost after receipt: %+v", v)
	}
	if v.PurchaseValue == nil || v.PurchaseValue.String() != "100.00" {
		t.Fatalf("issue one, receive two at 100: remaining %s valued at %v, want 100.00", v.Quantity, v.PurchaseValue)
	}
}

func TestFractionalReceiptCost(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ price, average, margin string }{
		{"0.00499", "0.00", "50.10"},
		{"0.00500", "0.01", "50.00"},
		{"0.00501", "0.01", "49.90"},
	} {
		v := Value(Options{RetailPrice: m("0.01"), Moves: []Move{
			{ID: 1, Quantity: q("0.001"), Price: m(tc.price)},
			{ID: 2, Quantity: q("0.002"), Price: m(tc.price)},
			{ID: 3, Quantity: q("-0.001"), Price: m("0.01")},
		}})
		if got := s(v.AverageCost, v.Margin, v.Margins[2].Margin); got != tc.average+" "+tc.margin+" "+tc.margin {
			t.Errorf("unit cost %s: got %s", tc.price, got)
		}
	}
}

func TestFullHistoryAfterDepletingStock(t *testing.T) {
	t.Parallel()
	moves := []Move{
		{ID: 4, MovedOn: "2026-09-10", Quantity: q("-1"), Price: m("9")},
		{ID: 3, MovedOn: "2026-09-10", Quantity: q("2"), Price: m("6")},
		{ID: 1, MovedOn: "2026-09-01", Quantity: q("3"), Price: m("4")},
		{ID: 2, MovedOn: "2026-09-05", Quantity: q("-3"), Price: m("6")},
	}
	v := Value(Options{Moves: moves})
	if v.Received.String() != "5.000" || v.Issued.String() != "-4.000" || v.Quantity.String() != "1.000" {
		t.Fatalf("received %s, issued %s, balance %s", v.Received, v.Issued, v.Quantity)
	}
	if got := s(v.AverageCost, v.PurchaseValue, v.AverageMargin); got != "6.00 6.00 33.30" {
		t.Fatal(got)
	}
}
