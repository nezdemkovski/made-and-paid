package inventory

import (
	"strings"
	"testing"

	"github.com/invopop/gobl/currency"

	"app/support/tax/decimal"
)

func m(s string) decimal.Money    { return decimal.NewMoney(decimal.MustParse(s)) }
func q(s string) decimal.Quantity { return decimal.NewQuantity(decimal.MustParse(s)) }
func s(ms ...*decimal.Money) string {
	out := make([]string, len(ms))
	for i, x := range ms {
		out[i] = x.Rescale(2).String()
	}
	return strings.Join(out, " ")
}

func TestSaleValueRoundsTheWholeStockOnce(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ quantity, price, want string }{
		{"0", "100.00", "0.00"},
		{"0.499", "0.01", "0.00"},
		{"0.500", "0.01", "0.01"},
		{"-0.500", "0.01", "-0.01"},
		{"1.005", "1", "1.01"},
	} {
		if got := SaleValue(q(tc.quantity), m(tc.price)).String(); got != tc.want {
			t.Errorf("%s units at %s: got %s, want %s", tc.quantity, tc.price, got, tc.want)
		}
	}
}

func TestWeightedAverageCostAndMargins(t *testing.T) {
	t.Parallel()
	v := Value(Options{RetailPrice: m("150"), PeriodIDs: []int{2, 3}, Moves: []Move{
		{ID: 1, MovedOn: "2026-01-01", Quantity: q("10"), Price: m("100")},
		{ID: 2, MovedOn: "2026-01-05", Quantity: q("10"), Price: m("140")},
		{ID: 3, MovedOn: "2026-01-10", Quantity: q("-5"), Price: m("150")},
	}})
	if got := s(v.AverageCost, v.PurchaseValue, &v.SaleValue, v.MarginAmount, v.Margin, v.Margins[2].Margin); got != "120.00 1800.00 2250.00 30.00 20.00 20.00" {
		t.Fatal(got)
	}
	if v.Quantity.String() != "15.000" || v.Received.String() != "10.000" || v.Issued.String() != "-5.000" || s(v.AverageMargin) != "20.00" {
		t.Fatalf("quantities %v %v %v", v.Quantity, v.Received, v.Issued)
	}
}

func TestMovesCountInDateOrder(t *testing.T) {
	t.Parallel()
	v := Value(Options{Moves: []Move{
		{ID: 1, MovedOn: "2026-01-01", Quantity: q("10"), Price: m("100")},
		{ID: 3, MovedOn: "2026-01-10", Quantity: q("-5"), Price: m("150.00")},
		{ID: 2, MovedOn: "2026-01-05", Quantity: q("10.5"), Price: m("140")},
	}})
	if got := s(v.AverageCost, v.Margins[1].Margin); got != "120.49 19.70" || v.Margins[0].Margin != nil || v.Margin != nil {
		t.Fatalf("%s %+v", got, v.Margins)
	}
}

func TestNoReceiptsNoCost(t *testing.T) {
	t.Parallel()
	v := Value(Options{Moves: []Move{{ID: 1, MovedOn: "2026-01-01", Quantity: q("-1"), Price: m("10")}}})
	if v.AverageCost != nil || v.Margins[0].Margin != nil || v.AverageMargin != nil {
		t.Fatalf("%+v", v)
	}
}

func TestMarginsDoNotDependOnHowThePriceIsWritten(t *testing.T) {
	t.Parallel()
	for _, price := range []string{"150", "150.0", "150.00"} {
		t.Run(price, func(t *testing.T) {
			t.Parallel()
			v := Value(Options{RetailPrice: m(price), Moves: []Move{
				{ID: 1, MovedOn: "2026-01-01", Quantity: q("10"), Price: m("100")},
				{ID: 2, MovedOn: "2026-01-02", Quantity: q("10"), Price: m("141")},
				{ID: 3, MovedOn: "2026-01-03", Quantity: q("-1"), Price: m(price)},
			}})
			if got := s(v.MarginAmount, v.Margin, v.Margins[2].Margin); got != "29.50 19.70 19.70" {
				t.Fatal(got)
			}
		})
	}
}

func TestOpeningStockFirstAndIssuesAtTheMovingAverage(t *testing.T) {
	t.Parallel()
	v := Value(Options{RetailPrice: m("150"), Moves: []Move{
		{ID: 1, MovedOn: "2026-12-01", Quantity: q("10"), Price: m("100"), Opening: true},
		{ID: 2, MovedOn: "2025-06-15", Quantity: q("5"), Price: m("130.333")},
		{ID: 3, MovedOn: "2025-06-20", Quantity: q("-4"), Price: m("160")},
		{ID: 4, MovedOn: "2025-06-25", Quantity: q("2.5"), Price: m("99.99")},
	}})
	if got := s(v.AverageCost, v.PurchaseValue, &v.SaleValue, v.MarginAmount, v.Margin, v.Margins[2].Margin); got != "108.24 1461.20 2025.00 41.76 27.80 31.20" {
		t.Fatal(got)
	}
}

func TestMarginUsesTheUnroundedAveragePurchasePrice(t *testing.T) {
	t.Parallel()
	v := Value(Options{RetailPrice: m("2.00"), Moves: []Move{
		{ID: 1, Quantity: q("1"), Price: m("1.00")},
		{ID: 2, Quantity: q("1"), Price: m("1.01")},
		{ID: 3, Quantity: q("-1"), Price: m("2.00")},
	}})
	if got := s(v.AverageCost, v.MarginAmount, v.Margin, v.Margins[2].Margin); got != "1.01 1.00 49.80 49.80" {
		t.Fatal(got)
	}
}

func TestPeriodMarginUsesTotalProfitAndRevenue(t *testing.T) {
	t.Parallel()
	moves := []Move{
		{ID: 1, Quantity: q("2"), Price: m("1")},
		{ID: 2, Quantity: q("-1"), Price: m("3")},
		{ID: 3, Quantity: q("-1"), Price: m("1")},
		{ID: 4, Quantity: q("3"), Price: m("1")},
		{ID: 5, Quantity: q("-2"), Price: m("3")},
		{ID: 6, Quantity: q("-1"), Price: m("1")},
	}
	for _, tc := range []struct {
		ids  []int
		want string
	}{{[]int{2, 3}, "50.0"}, {nil, "54.5"}, {[]int{5, 6}, "57.1"}} {
		v := Value(Options{Moves: moves, PeriodIDs: tc.ids})
		if v.AverageMargin == nil || v.AverageMargin.String() != tc.want {
			t.Errorf("moves %v: got %v, want %s", tc.ids, v.AverageMargin, tc.want)
		}
	}
}
func TestMarginRoundsSignedProfitOnce(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ cost, want string }{{"0.9995", "0.1"}, {"1.0005", "-0.1"}, {"1.00049", "0.0"}} {
		v := Value(Options{Moves: []Move{{ID: 1, Quantity: q("2"), Price: m(tc.cost)}, {ID: 2, Quantity: q("-2"), Price: m("1")}}})
		if v.AverageMargin == nil || v.AverageMargin.String() != tc.want {
			t.Errorf("cost %s: got %v, want %s", tc.cost, v.AverageMargin, tc.want)
		}
	}
}

func TestStockValuationUsesCurrencySubunits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		unit                                          currency.Code
		purchase, retail, purchaseValue, sale, margin string
	}{
		{"KWD", "0.107", "0.307", "0.161", "0.461", "0.200"},
		{"JPY", "101", "125.25", "152", "188", "24"},
	} {
		v := Value(Options{RetailPrice: m(tc.retail).In(tc.unit), Moves: []Move{{ID: 1, Quantity: q("1.5"), Price: m(tc.purchase)}}})
		if v.AverageCost.String() != tc.purchase || v.PurchaseValue.String() != tc.purchaseValue || v.SaleValue.String() != tc.sale || v.MarginAmount.String() != tc.margin {
			t.Errorf("%s: average %s, purchase %s, sale %s, margin %s", tc.unit, v.AverageCost, v.PurchaseValue, v.SaleValue, v.MarginAmount)
		}
	}
}
