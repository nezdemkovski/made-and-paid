package documents

import (
	"errors"
	"strings"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestIncomingPaymentMatches(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		amount, limit string
		match, cover  bool
	}{
		{"100", "0", true, true},
		{"101.99", "1.99", true, true},
		{"98.01", "1.99", true, true},
		{"97.99", "1.99", false, false},
	} {
		p := PaymentMatch{Amount: decimal.MustParse(tc.amount), Remaining: decimal.Int(100), AdjustmentLimit: decimal.MustParse(tc.limit)}
		if p.Matches() != tc.match || p.Covers() != tc.cover {
			t.Errorf("%s: match %t, covered %t", tc.amount, p.Matches(), p.Covers())
		}
	}
}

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

func TestEqualRatesKeepTheirOrder(t *testing.T) {
	t.Parallel()
	foreign := strings.Replace(line("1", "200", "21%"), `"cat": "VAT"`, `"cat": "VAT", "country":"NL"`, 1)
	doc := invoice("", line("1", "100", "21%")+","+foreign)
	c := calculate(t, doc, Options{})
	if len(c.VATRates) != 2 {
		t.Fatalf("want two tax jurisdictions, got %v", c.VATRates)
	}
	rows := AfterDeductions(c.Invoice.Currency, c.VATRates, []RateRow{rateRow(12, "50", "6")})
	if len(rows) != 3 || amounts(rows[0].Base, rows[1].Base, rows[2].Base) != "100.00 200.00 -50.00" {
		t.Fatalf("deductions %+v", rows)
	}
	discounts, err := DiscountOwned(DiscountOptions{Invoice: decoded(t, doc), Percent: num.MakePercentage(10, 2)})
	if err != nil {
		t.Fatal(err)
	}
	if got := parts(discounts); got != "{21 -10.00} {21 -20.00}" {
		t.Fatalf("discounts %s", got)
	}
}

func TestSupplierRegimeSetsLocalCurrencyBeforeConversion(t *testing.T) {
	t.Parallel()
	inv := decoded(t, invoice(`, "currency":"EUR"`, line("1", "100", "21%")))
	inv.Regime = tax.Regime{}
	calc, err := CalculateOwned(inv, Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	if !calc.Foreign || calc.Local == nil {
		t.Fatal("missing local totals")
	}
	if got := amounts(calc.Local.Sum, calc.Local.Tax, calc.Local.Payable); got != "2500.00 525.00 3025.00" {
		t.Fatal(got)
	}
}

func TestLocalConversionErrorStopsCalculation(t *testing.T) {
	t.Parallel()
	inv := decoded(t, invoice(`, "currency":"EUR"`, line("1", "100", "21%")))
	unavailable := errors.New("conversion unavailable")
	_, err := CalculateOwned(inv, Options{ExchangeRate: decimal.Int(25), LocalTotals: func(_ string, _ *bill.Invoice, _ currency.Code) (country.LocalTotals, bool, error) {
		return country.LocalTotals{}, false, unavailable
	}})
	if !errors.Is(err, unavailable) {
		t.Fatalf("expected conversion error, got %v", err)
	}
}

func TestLastRateReceivesRemainingCents(t *testing.T) {
	t.Parallel()
	rates := []RateRow{rateRow(21, "100", "21"), rateRow(12, "100", "12"), rateRow(0, "100", "0")}
	for _, tc := range []struct{ amount, want string }{
		{"0.01", "{21 0.00} {12 0.00} {0 0.01}"},
		{"-0.01", "{21 0.00} {12 0.00} {0 -0.01}"},
	} {
		split, err := SplitPayment(SplitOptions{Currency: currency.CZK, Amount: decimal.MustParse(tc.amount), Rates: rates})
		if err != nil {
			t.Fatal(err)
		}
		if got := parts(split); got != tc.want {
			t.Errorf("%s: %s", tc.amount, got)
		}
	}
}
