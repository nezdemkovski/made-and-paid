package documents

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	"app/support/tax/decimal"
)

func rateRow(percent int64, base, vat string) RateRow {
	return RateRow{num.MakePercentage(percent, 2), decimal.MustParse(base), decimal.MustParse(vat)}
}

func parts(list []RateAmount) string {
	out := make([]string, len(list))
	for i, p := range list {
		out[i] = fmt.Sprintf("{%s %s}", p.Percent.StringWithoutSymbol(), p.Amount)
	}
	return strings.Join(out, " ")
}

func TestSplitPayment(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		amount string
		rates  []RateRow
		want   string
	}{
		{name: "by the gross totals of the rates", amount: "1000",
			rates: []RateRow{rateRow(21, "1000", "210"), rateRow(0, "0", "0"), rateRow(12, "500", "60")}, want: "{21 683.62} {12 316.38}"},
		{name: "just below a half cent", amount: "0.01", rates: []RateRow{rateRow(21, "10000", "0"), rateRow(12, "10000.01", "0")}, want: "{21 0.00} {12 0.01}"},
		{name: "large mixed payment", amount: "1000000000", rates: []RateRow{rateRow(21, "1000000000", "0"), rateRow(12, "1000000001", "0")}, want: "{21 499999999.75} {12 500000000.25}"},
		{name: "whole on a single rate", amount: "333.33", rates: []RateRow{rateRow(21, "1000", "210")}, want: "{21 333.33}"},
		{name: "whole at zero without rates", amount: "500", want: "{0 500.00}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			split, err := SplitPayment(SplitOptions{Currency: currency.CZK, Amount: decimal.MustParse(tc.amount), Rates: tc.rates})
			if err != nil {
				t.Fatal(err)
			}
			if got := parts(split); got != tc.want {
				t.Fatalf("parts %s", got)
			}
		})
	}
}

func TestPaymentSplitKeepsRoundingWithinRemainingBands(t *testing.T) {
	t.Parallel()
	reduced := RateRow{Percent: num.MakePercentage(55, 3), Base: decimal.MustParse("100"), VAT: decimal.MustParse("5.50")}
	rates := []RateRow{rateRow(20, "100", "20"), rateRow(10, "100", "10"), reduced, rateRow(0, "1", "0")}
	reversed := []RateRow{rates[3], rates[2], rates[1], rates[0]}
	for _, tc := range []struct {
		code   currency.Code
		amount string
		bands  []RateRow
		want   string
	}{
		{currency.EUR, "0.02", rates, "{20 0.01} {10 0.01} {5.5 0.00} {0 0.00}"},
		{currency.EUR, "-0.02", rates, "{20 -0.01} {10 -0.01} {5.5 0.00} {0 0.00}"},
		{currency.EUR, "0.02", reversed, "{0 0.00} {5.5 0.01} {10 0.01} {20 0.00}"},
		{currency.EUR, "336.48", rates, "{20 119.99} {10 109.99} {5.5 105.50} {0 1.00}"},
		{currency.EUR, "336.50", rates, "{20 120.00} {10 110.00} {5.5 105.50} {0 1.00}"},
		{currency.EUR, "0", rates, "{20 0.00} {10 0.00} {5.5 0.00} {0 0.00}"},
		{currency.KWD, "0.002", rates, "{20 0.001} {10 0.001} {5.5 0.000} {0 0.000}"},
		{currency.JPY, "2", []RateRow{rateRow(10, "100", "10"), rateRow(8, "100", "8"), rateRow(5, "100", "5"), rateRow(0, "1", "0")}, "{10 1} {8 1} {5 0} {0 0}"},
	} {
		got, err := SplitPayment(SplitOptions{Currency: tc.code, Amount: decimal.MustParse(tc.amount), Rates: tc.bands})
		if err != nil || parts(got) != tc.want {
			t.Errorf("%s %s: got %s, %v, want %s", tc.code, tc.amount, parts(got), err, tc.want)
		}
	}
}

func TestOverpaymentKeepsItsSignWhenRoundedSharesExhaustIt(t *testing.T) {
	t.Parallel()
	rates := []RateRow{rateRow(25, "0.04", "0"), rateRow(20, "0.04", "0"), rateRow(15, "0.04", "0"), rateRow(10, "0.04", "0"), rateRow(5, "0.04", "0"), rateRow(0, "0.01", "0")}
	got, err := SplitPayment(SplitOptions{Currency: currency.EUR, Amount: decimal.MustParse("0.24"), Rates: rates})
	if err != nil || parts(got) != "{25 0.05} {20 0.05} {15 0.05} {10 0.05} {5 0.04} {0 0.00}" {
		t.Fatalf("overpayment split %s, %v", parts(got), err)
	}
}

func TestSplitPaymentRefusesRatesWithOppositeSigns(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, amount string
		rates        []RateRow
	}{
		{"half", "56", []RateRow{rateRow(21, "1000", "210"), rateRow(0, "-1210", "0"), rateRow(12, "100", "12")}},
		{"full", "112", []RateRow{rateRow(21, "1000", "210"), rateRow(0, "-1210", "0"), rateRow(12, "100", "12")}},
		{"overpaid", "1000", []RateRow{rateRow(21, "1000", "210"), rateRow(0, "-1210", "0"), rateRow(12, "100", "12")}},
		{"negative first", "100", []RateRow{rateRow(0, "-10", "0"), rateRow(21, "100", "21")}},
		{"opposite signs netting to zero", "100", []RateRow{rateRow(21, "100", "21"), rateRow(12, "-108.04", "-12.96")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			split, err := SplitPayment(SplitOptions{Currency: currency.CZK, Amount: decimal.MustParse(tc.amount), Rates: tc.rates})
			if !errors.Is(err, ErrMixedRateSigns) || split != nil {
				t.Fatalf("split %v, error %v", parts(split), err)
			}
		})
	}
}

func TestDiscount(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		lines   string
		percent int64
		want    string
	}{
		{name: "off each rate apart, highest first", lines: line("2", "500", "21%") + "," + line("1", "300", "12%") + "," + line("1", "100", "21%"),
			percent: 10, want: "{21 -110.00} {12 -30.00}"},
		{name: "a rate with nothing to take off left out", lines: line("1", "0", "21%") + "," + line("1", "99.99", "12%"),
			percent: 15, want: "{12 -15.00}"},
		{name: "a document without VAT at zero", lines: `{"quantity": "1", "item": {"name": "Bez DPH", "price": "99.99"}}`,
			percent: 15, want: "{0.0 -15.00}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := DiscountOwned(DiscountOptions{Invoice: decoded(t, invoice(`, "tax": {"rounding": "currency"}`, tc.lines)), Percent: num.MakePercentage(tc.percent, 2)})
			if err != nil {
				t.Fatal(err)
			}
			if parts(got) != tc.want {
				t.Fatalf("discount %s", parts(got))
			}
		})
	}
}

func TestAfterDeductions(t *testing.T) {
	t.Parallel()
	c := calculate(t, invoice(`, "tax": {"rounding": "currency"}`, line("1", "1000", "21%")+","+line("1", "100", "12%")), Options{})
	got := AfterDeductions(c.Invoice.Currency, c.VATRates, []RateRow{rateRow(21, "300", "63"), rateRow(10, "50", "5"), rateRow(21, "200", "42")})
	var rows []string
	for _, r := range got {
		rows = append(rows, fmt.Sprintf("{%s %s %s}", fmt.Sprint(r.Percent.Amount().Float64()), r.Base, r.VAT))
	}
	if strings.Join(rows, " ") != "{21 500.00 105.00} {12 100.00 12.00} {10 -50.00 -5.00}" {
		t.Fatalf("after %v", rows)
	}
	if AfterDeductions(c.Invoice.Currency, c.VATRates, nil) != nil {
		t.Fatal("rows without deductions")
	}
}

func TestUntaxedAdvance(t *testing.T) {
	t.Parallel()
	taxed := []num.Amount{decimal.MustParse("120.50")}
	if got := UntaxedAdvance(decimal.Int(150), taxed); got.String() != "29.50" {
		t.Fatal(got)
	}
	if got := UntaxedAdvance(decimal.Int(120), taxed); !got.IsZero() {
		t.Fatal(got)
	}
}

func TestCoveringPayment(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		total, first, second string
		want                 int
	}{
		{"1000", "500", "500", 1}, {"600", "600", "500", 0}, {"-100", "-99.99", "-0.01", 1}, {"-80", "-100", "-10", 0}, {"100", "50", "49.99", -1},
	} {
		got := CoveringPayment(decimal.MustParse(tc.total), []num.Amount{decimal.MustParse(tc.first), decimal.MustParse(tc.second)})
		if got != tc.want {
			t.Errorf("%+v: got %d", tc, got)
		}
	}
}

func TestPaymentSplitsUseCurrencySubunits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		code                        currency.Code
		amount, first, second, want string
	}{
		{currency.KWD, "0.307", "0.001", "0.003", "{20 0.077} {10 0.230}"},
		{currency.JPY, "307", "1", "3", "{20 77} {10 230}"},
	} {
		opts := SplitOptions{Currency: tc.code, Amount: decimal.MustParse(tc.amount), Rates: []RateRow{rateRow(20, tc.first, "0"), rateRow(10, tc.second, "0")}}
		split, err := SplitPayment(opts)
		if err != nil {
			t.Fatal(err)
		}
		if got := parts(split); got != tc.want {
			t.Errorf("%s payment split %s, want %s", tc.code, got, tc.want)
		}
	}
}

func TestDeductionsKeepTheThirdCurrencyPlace(t *testing.T) {
	t.Parallel()
	r := rateRow(10, "1.234", "0.123")
	rates := []*tax.RateTotal{{Percent: &r.Percent, Base: r.Base, Amount: r.VAT}}
	got := AfterDeductions(currency.KWD, rates, []RateRow{rateRow(10, "0.121", "0.012")})
	if len(got) != 1 || got[0].Base.String() != "1.113" || got[0].VAT.String() != "0.111" {
		t.Fatalf("deducted KWD totals: %+v", got)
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

func TestUnconvertibleItemPreventsValidationAndDiscountAllocation(t *testing.T) {
	t.Parallel()
	doc := invoice(`, "currency":"CZK"`, line("1", "100", "21%"))
	inv := decoded(t, doc)
	inv.Lines[0].Item.Currency = currency.USD
	const cause = "lines: 0: item: no exchange rate found from 'USD' to 'CZK'"
	var refusal *RefusedError
	prepared, err := PrepareOwned(inv, Options{Validate: true, RoundTotal: true})
	if prepared != nil || !errors.As(err, &refusal) || err.Error() != "documents: refused: calculation: "+cause {
		t.Fatalf("invoice %+v, error %v", prepared, err)
	}
	inv = decoded(t, doc)
	inv.Lines[0].Item.Currency = currency.USD
	parts, err := DiscountOwned(DiscountOptions{Invoice: inv, Percent: num.MakePercentage(10, 2)})
	if parts != nil || !errors.As(err, &refusal) || err.Error() != "documents: refused: "+cause {
		t.Fatalf("discounts %v, error %v", parts, err)
	}
}
