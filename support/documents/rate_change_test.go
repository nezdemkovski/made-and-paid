package documents

import (
	"testing"

	"go.laravel.com/numeric"

	"app/models"
)

func TestHistoricalQuantityMustMultiplyBackToItsCoveredAmount(t *testing.T) {
	n := numeric.MustParse
	for _, tc := range []struct{ qty, price, covered, oldQty, newQty, oldPrice, newPrice string }{
		{"3", "75", "100", "1", "1", "100", "125"},
		{"2.125", "100", "112.5", "1.125", "1", "100", "100"},
		{"2.125", "75.55", "100", "1", "1", "100", "60.54375"},
	} {
		line := models.DocumentLine{Quantity: n(tc.qty), UnitPrice: n(tc.price), VatRate: n("12")}
		c := Calculation{Regime: "CZ", ChargeVat: true, Lines: []models.DocumentLine{line}, Advances: []models.InvoiceAdvance{{VatRows: []models.AdvanceVatRow{{Rate: n("15"), Base: n(tc.covered)}}}}}
		c.IssuedOn.Year = 2026
		rows := c.settlementLines()
		if len(rows) != 2 || !rows[0].Quantity.Equal(n(tc.oldQty)) || !rows[1].Quantity.Equal(n(tc.newQty)) || !rows[0].UnitPrice.Equal(n(tc.oldPrice)) || !rows[1].UnitPrice.Equal(n(tc.newPrice)) || !c.Lines[0].Quantity.Equal(n(tc.qty)) {
			t.Errorf("%+v: got %+v", tc, rows)
		}
	}
}

func TestHistoricalSplitDefersInvalidAmountsToDocumentValidation(t *testing.T) {
	n := numeric.MustParse
	huge := n("1000000000000000000")
	c := Calculation{Regime: "CZ", ChargeVat: true, Lines: []models.DocumentLine{{Quantity: n("2"), UnitPrice: n("100"), VatRate: n("12")}}, Advances: []models.InvoiceAdvance{{VatRows: []models.AdvanceVatRow{{Rate: n("15"), Base: n("100")}}}}}
	c.IssuedOn.Year = 2026
	for _, field := range []*numeric.Decimal{&c.Advances[0].VatRows[0].Base, &c.Advances[0].VatRows[0].Vat, &c.Lines[0].UnitPrice, &c.Lines[0].Quantity} {
		saved := *field
		*field = huge
		if rows := c.settlementLines(); len(rows) != 1 || !rows[0].VatRate.Equal(n("12")) {
			t.Errorf("invalid input split: %+v", rows)
		}
		*field = saved
	}
}

func TestExactAdvanceLeavesOnlyTheHistoricalRateAndOriginalQuantity(t *testing.T) {
	t.Parallel()
	n := numeric.MustParse
	c := Calculation{
		Regime: "CZ", ChargeVat: true,
		Lines:    []models.DocumentLine{{Quantity: n("2"), UnitPrice: n("100"), VatRate: n("12")}},
		Advances: []models.InvoiceAdvance{{VatRows: []models.AdvanceVatRow{{Rate: n("15"), Base: n("200")}}}},
	}
	c.IssuedOn.Year = 2026
	rows := c.settlementLines()
	if len(rows) != 1 || !rows[0].Quantity.Equal(n("2")) || !rows[0].UnitPrice.Equal(n("100")) || !rows[0].VatRate.Equal(n("15")) {
		t.Fatalf("settlement lines %+v", rows)
	}
}
