package documents

import (
	"testing"

	"go.laravel.com/numeric"

	"app/models"
	"app/support/tax/decimal"
)

func TestSettlementSummaryRoundsOnlyTheCombinedNetUnitPrice(t *testing.T) {
	line := models.DocumentLine{Quantity: numeric.FromInt(8), UnitPrice: numeric.MustParse("15.125")}
	for _, tc := range []struct {
		inclusive   bool
		amount, net string
	}{{true, "121.01", "12.5013"}, {false, "100.01", "15.125"}} {
		got := settlementSummary(decimal.MustParse("100.01"), decimal.Int(21), line, tc.inclusive)
		if got.NetUnitPrice.String() != tc.net || got.Amount.String() != tc.amount || got.Base.String() != "100.01" || got.WithVat.String() != "121.01" {
			t.Errorf("inclusive %t: %+v", tc.inclusive, got)
		}
	}
}
