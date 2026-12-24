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

func TestFreeIssuesReduceStockWithoutReducingTheMarginOfPaidSales(t *testing.T) {
	t.Parallel()
	v := Value(Options{PeriodIDs: []int{2, 3}, Moves: []Move{
		{ID: 1, Quantity: q("5"), Price: m("12")},
		{ID: 2, Quantity: q("-2"), Price: m("0")},
		{ID: 3, Quantity: q("-1"), Price: m("20")},
	}})
	if v.Quantity.String() != "2.000" || v.Issued.String() != "-3.000" || v.PurchaseValue.String() != "24.00" {
		t.Fatalf("quantity %s, issued %s, purchase value %v", v.Quantity, v.Issued, v.PurchaseValue)
	}
	if v.Margins[1].Margin != nil || v.AverageMargin == nil || v.AverageMargin.String() != "40.0" {
		t.Fatalf("free issue margin %v, period margin %v", v.Margins[1].Margin, v.AverageMargin)
	}
}

func TestOnlyUnitsLeftAfterCoveringAShortageEnterTheNextWeightedAverage(t *testing.T) {
	t.Parallel()
	v := Value(Options{RetailPrice: m("25"), Moves: []Move{
		{ID: 1, Quantity: q("2"), Price: m("10")},
		{ID: 2, Quantity: q("-5"), Price: m("15")},
		{ID: 3, Quantity: q("4"), Price: m("20")},
		{ID: 4, Quantity: q("3"), Price: m("16")},
	}})
	if v.Quantity.String() != "4.000" || v.AverageCost.String() != "17.00" || v.PurchaseValue.String() != "68.00" || v.Margin.String() != "32.0" {
		t.Fatalf("four units after shortage: %+v", v)
	}
}

func TestFreightIsAllocatedOnceAcrossTheWholeReceiptIncludingShortages(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ opening, average, value string }{
		{"2", "120.00", "480.00"}, {"0", "140.00", "280.00"}, {"-1", "140.00", "140.00"},
	} {
		v := Value(Options{Moves: []Move{
			{ID: 1, Quantity: q(tc.opening), Price: m("100")},
			{ID: 2, Quantity: q("2"), Price: m("125"), AcquisitionCost: m("30")},
		}})
		if got := s(v.AverageCost, v.PurchaseValue); got != tc.average+" "+tc.value {
			t.Errorf("opening %s: %s", tc.opening, got)
		}
	}
}

func TestStocktakeCapsProceedsAtCostAndRoundsAfterMultiplication(t *testing.T) {
	t.Parallel()
	if (Valuation{}).StocktakeValue(m("2")) != nil {
		t.Fatal("no cost basis")
	}
	v := Value(Options{Moves: []Move{{ID: 1, Quantity: q("2.5"), Price: m("10")}}})
	for price, want := range map[string]string{"8.002": "20.01", "12": "25.00", "0": "0.00"} {
		if got := v.StocktakeValue(m(price)); got == nil || got.String() != want {
			t.Errorf("net %s: %v, want %s", price, got, want)
		}
	}
	v = Value(Options{Moves: []Move{{ID: 1, Quantity: q("1"), Price: m("10")}, {ID: 2, Quantity: q("-2")}}})
	if v.StocktakeValue(m("2")) != nil {
		t.Fatal("negative stock")
	}
}

func TestReceiptCoveringAShortageKeepsFreightBelowTheHalfCent(t *testing.T) {
	t.Parallel()
	v := Value(Options{Moves: []Move{
		{ID: 1, Quantity: q("-1")},
		{ID: 2, Quantity: q("3000000"), Price: m("1"), AcquisitionCost: m("14999.99")},
	}})
	if got := s(v.AverageCost, v.PurchaseValue); got != "1.00 3014998.99" {
		t.Fatalf("average and carrying value %s", got)
	}
}
