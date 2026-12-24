package reports

import "testing"

func TestTurnoverLeavesOutReverseCharge(t *testing.T) {
	t.Parallel()
	b := Turnover(TurnoverOptions{Limit: m("2000000"), Rows: []TurnoverRow{
		{Amount: m("1500000")}, {Amount: m("700000"), ReverseCharge: true}, {Amount: m("600000"), Abroad: true},
	}})
	if s(b.Amount, b.Total, b.ReverseCharge, b.Abroad, b.Share) != "2100000.00 2800000.00 700000.00 600000.00 100.00" || !b.Exceeded {
		t.Fatalf("turnover %+v", b)
	}
	if none := Turnover(TurnoverOptions{Limit: m("0")}); s(none.Share) != "0.00" || none.Exceeded {
		t.Fatalf("no limit %+v", none)
	}
}

func TestFullTurnoverGaugeDoesNotImplyTheLimitWasExceeded(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		amount   string
		exceeded bool
	}{
		{"1999999.99", false},
		{"2000000.00", false},
		{"2000000.01", true},
	} {
		got := Turnover(TurnoverOptions{Limit: m("2000000"), Rows: []TurnoverRow{{Amount: m(tc.amount)}}})
		if s(got.Share) != "100.00" || got.Exceeded != tc.exceeded {
			t.Errorf("amount %s: share %s, exceeded %t, want 100.00 and %t", tc.amount, s(got.Share), got.Exceeded, tc.exceeded)
		}
	}
}

func TestTurnoverSeparatesReviewedPlaceAndSupplyFromPendingEstimates(t *testing.T) {
	t.Parallel()
	included, excluded, outside := TurnoverIncluded, TurnoverExcluded, TurnoverOutside
	got := Turnover(TurnoverOptions{Limit: m("1000"), Rows: []TurnoverRow{
		{Class: &included, Amount: m("600"), ReverseCharge: true},
		{Class: &included, Amount: m("350"), ExcludedPart: m("100"), Abroad: true},
		{Class: &included, Amount: m("-55.75")},
		{Class: &excluded, Amount: m("200000")},
		{Class: &outside, Amount: m("10000")},
		{Amount: m("205.76"), Documents: 2},
		{Amount: m("70"), Documents: 1, ReverseCharge: true},
	}})
	if s(got.Amount, got.Confirmed, got.Provisional, got.Unreviewed, got.Total) != "1000.01 794.25 205.76 275.76 211170.01" || got.UnreviewedCount != 3 || !got.Exceeded {
		t.Fatalf("turnover %+v", got)
	}
}

func TestTurnoverAdjustmentCrossesThresholdWithoutAddingInvoices(t *testing.T) {
	t.Parallel()
	opts := TurnoverOptions{Limit: m("2000000"), Adjustment: m("0.02"), Rows: []TurnoverRow{{Amount: m("1999999.99"), Documents: 1}}}
	got := Turnover(opts)
	if !got.Exceeded || got.UnreviewedCount != 1 || s(got.Amount, got.Confirmed, got.Total) != "2000000.01 0.02 1999999.99" {
		t.Fatal(got)
	}
	opts.Adjustment = m("-0.01")
	got = Turnover(opts)
	if got.Exceeded || s(got.Amount, got.Total) != "1999999.98 1999999.99" {
		t.Fatal(got)
	}
}
