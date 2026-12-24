package documents

import (
	"errors"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestConvertsAForeignCurrencyDocumentIntoCZK(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		extra string
		opts  Options
	}{
		{name: "rate in the document", extra: `, "currency": "EUR", "exchange_rates": [{"from": "EUR", "to": "CZK", "amount": "24.41"}]`},
		{name: "rate given", extra: `, "currency": "EUR"`, opts: Options{ExchangeRate: num.MakeAmount(2441, 2)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := calculate(t, invoice(tc.extra, line("1", "100", "21%")), tc.opts)
			if !c.Foreign || c.Local == nil {
				t.Fatal("no CZK totals")
			}
			r := c.Local.Taxes.Category(tax.CategoryVAT).Rates[0]
			if amounts(r.Base, r.Amount) != "2441.00 512.61" {
				t.Fatalf("CZK %+v", r)
			}
		})
	}
}

func TestIgnoresAnExchangeRateInTheRegimesCurrency(t *testing.T) {
	t.Parallel()
	if c := calculate(t, invoice("", line("1", "100", "21%")), Options{ExchangeRate: num.MakeAmount(2441, 2)}); c.Foreign {
		t.Fatal("local totals")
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

func TestFallbackConvertsTheRoundingOnceInTheRequestedCurrency(t *testing.T) {
	t.Parallel()
	c := calculate(t, invoice(`, "currency":"USD"`, line("1", "100.40", "21%")), Options{
		ExchangeRate: decimal.Int(2), LocalCurrency: currency.EUR, RoundTotal: true,
	})
	if c.Local == nil || c.Invoice.Totals.Rounding == nil {
		t.Fatalf("missing converted totals or rounding: %+v", c)
	}
	if got := amounts(*c.Invoice.Totals.Rounding, c.Invoice.Totals.Payable, c.Local.Sum, c.Local.Tax, c.Local.Payable); got != "-0.48 121.00 200.80 42.17 242.01" {
		t.Fatalf("rounding, payable, converted base, tax and payable: %s", got)
	}
}

func TestMissingExchangeRateRefusesForeignTotals(t *testing.T) {
	t.Parallel()
	inv := decoded(t, invoice(`, "currency":"EUR"`, line("1", "100", "21%")))
	got, err := CalculateOwned(inv, Options{})
	var refusal *RefusedError
	if got != nil || !errors.As(err, &refusal) || refusal.Err.Error() != "no exchange rate defined for 'EUR' to 'CZK'" {
		t.Fatalf("calculation %+v, error %v", got, err)
	}
}

func TestConvertedPayableRefusesToAddUnconvertedRounding(t *testing.T) {
	t.Parallel()
	inv, err := Prepare(invoice(`, "currency":"EUR"`, line("1", "100.40", "21%")), Options{RoundTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	totals, err := localTotalsWithRounding(inv, currency.CZK, &bill.Totals{Payable: decimal.MustParse("3037.00")})
	if err == nil || err.Error() != "no exchange rate from EUR to CZK" || !totals.Payable.IsZero() {
		t.Fatalf("payable %s, error %v", totals.Payable, err)
	}
}
