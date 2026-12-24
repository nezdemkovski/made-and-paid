package documents

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/schema"
)

func TestShowsNetLinesOfGrossPrices(t *testing.T) {
	t.Parallel()
	c := calculate(t, invoice(`, "tax": {"prices_include": "VAT"}`, line("1", "1000", "21%")), Options{})
	if r := c.VATRates[0]; amounts(r.Base, r.Amount) != "826.45 173.55" {
		t.Fatalf("rates %+v", r)
	}
	if len(c.Lines) != 1 || c.Lines[0].Total.String() != "1000.00" || !strings.HasPrefix(c.Lines[0].Sum.String(), "826.4") {
		t.Fatalf("net lines %+v", c.Lines)
	}
}

func TestDerivesTheNetLineFromItsGrossTotal(t *testing.T) {
	t.Parallel()
	c := calculate(t, invoice(`, "tax": {"prices_include": "VAT"}`, line("1000", "0.35", "21%")), Options{})
	if r := c.VATRates[0]; amounts(r.Base, r.Amount) != "289.26 60.74" {
		t.Fatalf("rates %+v", r)
	}
	if l := c.Lines[0]; amounts(l.Sum, l.Total, l.Price) != "289.26 350.00 0.2893" {
		t.Fatalf("net lines %+v", c.Lines)
	}
}

func TestGrossVATAtHalfASubunitReconcilesRateLineAndPayable(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ qty, price, base, vat, gross string }{
		{"1", "0.13", "0.12", "0.01", "0.13"},
		{"1", "0.14", "0.12", "0.02", "0.14"},
		{"1", "0.15", "0.13", "0.02", "0.15"},
		{"-1", "0.14", "-0.12", "-0.02", "-0.14"},
	} {
		c := calculate(t, invoice(`, "tax": {"prices_include": "VAT"}`, line(tc.qty, tc.price, "12%")), Options{})
		r, l, tot := c.VATRates[0], c.Lines[0], c.Invoice.Totals
		want := tc.base + " " + tc.vat + " " + tc.gross
		if got := amounts(r.Base, r.Amount, c.RateTotals[0]); got != want {
			t.Errorf("rate %s, want %s", got, want)
		}
		if got := amounts(tot.Total, tot.Tax, tot.Payable); got != want {
			t.Errorf("totals %s, want %s", got, want)
		}
		if got := amounts(l.Sum, l.Total); got != tc.base+" "+tc.gross {
			t.Errorf("line %s, want %s %s", got, tc.base, tc.gross)
		}
	}
}

func TestStatesNoVATInReverseCharge(t *testing.T) {
	t.Parallel()
	c := calculate(t, invoice(`, "tax": {"tags": ["reverse-charge"]}`,
		`{"quantity": "1", "item": {"name": "Montáž", "price": "1000"}, "taxes": [{"cat": "VAT", "key": "reverse-charge"}]}`), Options{})
	if amounts(c.Invoice.Totals.Tax, c.Invoice.Totals.Payable, c.Lines[0].Total) != "0.00 1000.00 1000.00" {
		t.Fatalf("totals %+v lines %+v", c.Invoice.Totals, c.Lines)
	}
}

func TestNetLinesPreserveTheEnteredGrossRefund(t *testing.T) {
	t.Parallel()
	inv, err := Prepare(invoice(`, "tax":{"prices_include":"VAT"}`, line("-1", "0.14", "12%")), Options{})
	if err != nil {
		t.Fatal(err)
	}
	lines, err := NetLines(inv)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || amounts(lines[0].Sum, lines[0].Total) != "-0.12 -0.14" {
		t.Fatalf("refund lines %+v", lines)
	}
	if inv.Tax.PricesInclude != "VAT" || amounts(*inv.Lines[0].Item.Price, *inv.Lines[0].Sum) != "0.14 -0.14" {
		t.Fatalf("gross invoice changed: %+v", inv.Lines[0])
	}
}

func TestNetLinesRefuseAnUnpricedForeignItem(t *testing.T) {
	t.Parallel()
	inv := decoded(t, invoice(`, "currency":"CZK","tax":{"prices_include":"VAT"}`, line("1", "121", "21%")))
	inv.Lines[0].Item.Currency = "USD"
	lines, err := NetLines(inv)
	var refusal *RefusedError
	if lines != nil || !errors.As(err, &refusal) || refusal.Err.Error() != "lines: 0: item: no exchange rate found from 'USD' to 'CZK'" {
		t.Fatalf("lines %+v, error %v", lines, err)
	}
}

func TestGrossLineCopyFailurePreservesTheInvalidComplementError(t *testing.T) {
	t.Parallel()
	inv := decoded(t, invoice(`, "tax":{"prices_include":"VAT"}`, line("1", "121", "21%")))
	inv.Complements = []*schema.Object{{}}
	calc, err := CalculateOwned(inv, Options{})
	var refusal *RefusedError
	var cause *json.MarshalerError
	if calc != nil || !errors.As(err, &refusal) || !errors.As(err, &cause) || err.Error() != "documents: refused: copy invoice: "+cause.Error() {
		t.Fatalf("calculation %+v, error %v", calc, err)
	}
}

func TestGrossLineCopyRefusesAnInvalidOperationDate(t *testing.T) {
	t.Parallel()
	inv := decoded(t, invoice(`, "tax":{"prices_include":"VAT"}`, line("1", "121", "21%")))
	inv.OperationDate = cal.NewDate(2026, 2, 29)
	calc, err := CalculateOwned(inv, Options{})
	var refusal *RefusedError
	var cause *time.ParseError
	if calc != nil || !errors.As(err, &refusal) || !errors.As(err, &cause) || cause.Value != "2026-02-29" || err.Error() != "documents: refused: copy invoice: "+cause.Error() {
		t.Fatalf("calculation %+v, error %v", calc, err)
	}
}

func TestGrossLinesShareTheRateRoundingAcrossInterleavedRates(t *testing.T) {
	t.Parallel()
	c := calculate(t, invoice(`, "tax": {"prices_include": "VAT"}`, strings.Join([]string{
		line("1", "0.14", "12%"), line("1", "1.21", "21%"), line("1", "0.14", "12%"),
	}, ",")), Options{})
	if got := amounts(c.Lines[0].Sum, c.Lines[1].Sum, c.Lines[2].Sum, c.Invoice.Totals.Total, c.Invoice.Totals.Tax); got != "0.12 1.00 0.13 1.25 0.24" {
		t.Fatal(got)
	}
}
