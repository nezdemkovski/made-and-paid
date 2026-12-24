package documents

import (
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/tax"

	"app/support/tax/decimal"
)

func TestDocumentBeforeCalculation(t *testing.T) {
	t.Parallel()
	inv := decoded(t, invoice("", line("1", "100", "21%")))
	inv.Regime = tax.Regime{}
	inv.Currency = "EUR"
	if got := vatRates(inv); len(got) != 0 {
		t.Fatal(got)
	}
	inv.Lines = append(inv.Lines, nil, &bill.Line{})
	if err := setUnits(inv, Options{UnitNames: []string{"ks", "ks", "ks"}, UnitKey: czechUnits}); err != nil {
		t.Fatal(err)
	}
	if got := inv.Lines[0].Item.Unit; got != "piece" {
		t.Fatalf("unit from supplier: %q", got)
	}
	if rates := exchangeRates(inv, Options{ExchangeRate: decimal.Int(25)}); len(rates) != 0 {
		t.Fatalf("rate without local currency: %v", rates)
	}
	inv.Supplier.TaxID = nil
	if got := regimeCountry(inv); got != "" {
		t.Fatalf("missing country: %s", got)
	}
	inv.Supplier = nil
	if got := regimeCountry(inv); got != "" {
		t.Fatalf("missing supplier: %s", got)
	}
}

func TestExplicitDocumentRegime(t *testing.T) {
	t.Parallel()
	inv := decoded(t, invoice("", line("1", "100", "21%")))
	inv.Supplier.TaxID = nil
	if err := setUnits(inv, Options{UnitNames: []string{"ks"}, UnitKey: czechUnits}); err != nil {
		t.Fatal(err)
	}
	if got := inv.Lines[0].Item.Unit; got != "piece" {
		t.Fatalf("unit from explicit country: %q", got)
	}
	if rates := exchangeRates(inv, Options{ExchangeRate: decimal.Int(25)}); len(rates) != 0 {
		t.Fatalf("exchange rate without document currency: %v", rates)
	}
	inv.Regime = tax.Regime{}
	inv.Currency = "CZK"
	if _, err := PrepareOwned(inv, Options{}); err != nil {
		t.Fatal(err)
	}
}
