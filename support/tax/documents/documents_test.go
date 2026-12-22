package documents

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	"app/support/tax/decimal"
)

const (
	supplier = `{"name": "Jan Novák", "tax_id": {"country": "CZ", "code": "12345679"}}`
	customer = `{"name": "Acme s.r.o.", "tax_id": {"country": "CZ", "code": "09982434"}}`
)

func invoice(extra, lines string) json.RawMessage {
	return json.RawMessage(`{"$schema": "https://gobl.org/draft-0/bill/invoice", "$regime": "CZ",
		"issue_date": "2026-12-01", "code": "2026-0001",
		"supplier": ` + supplier + `, "customer": ` + customer + `,
		"lines": [` + lines + `]` + extra + `}`)
}

func line(qty, price, percent string) string {
	return `{"quantity": "` + qty + `", "item": {"name": "Služba", "price": "` + price + `"},
		"taxes": [{"cat": "VAT", "percent": "` + percent + `"}]}`
}

func decoded(t *testing.T, doc json.RawMessage) *bill.Invoice {
	t.Helper()
	inv := new(bill.Invoice)
	if err := json.Unmarshal(doc, inv); err != nil {
		t.Fatal(err)
	}
	return inv
}

func calculate(t *testing.T, doc json.RawMessage, opts Options) *Calculation {
	t.Helper()
	c, err := CalculateOwned(decoded(t, doc), opts)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func amounts(list ...num.Amount) string {
	out := make([]string, len(list))
	for i, a := range list {
		out[i] = a.String()
	}
	return strings.Join(out, " ")
}

func TestCalculatesVATPerRate(t *testing.T) {
	t.Parallel()
	c := calculate(t, invoice(`, "tax": {"rounding": "currency"}`,
		line("1", "33.33", "21%")+","+line("1", "33.33", "21%")+","+line("1", "100", "12%")), Options{})
	if r := c.VATRates; amounts(r[0].Base, r[0].Amount, r[1].Amount) != "66.66 14.00 12.00" {
		t.Fatalf("rates %+v", r)
	}
	if amounts(c.Lines[0].Total, c.Lines[2].Total) != "40.33 112.00" {
		t.Fatalf("line totals %+v", c.Lines)
	}
	if amounts(c.RateTotals...) != "80.66 112.00" || c.Invoice.Totals.Payable.String() != "192.66" {
		t.Fatalf("rate totals %v payable %s", c.RateTotals, c.Invoice.Totals.Payable)
	}
	if c.Foreign || c.Local != nil {
		t.Fatal("local totals of a CZK document")
	}
}

func TestRoundsTheTotalToWholeUnits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		validate bool
	}{
		{name: "calculated"}, {name: "validated", validate: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tot := calculate(t, invoice("", line("1", "100.55", "21%")), Options{RoundTotal: true, Validate: tc.validate}).Invoice.Totals
			if amounts(tot.TotalWithTax, *tot.Rounding, tot.Payable) != "121.67 0.33 122.00" {
				t.Fatalf("totals %+v", tot)
			}
		})
	}
}

func TestRoundsTheAmountDueAfterAdvances(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, extra, lines, advance, want string
	}{
		{"advance with haléře", "", line("1", "1000.40", "21%"), "605.30", "1210.48 -0.18 1210.30 605.00"},
		{"half a unit due rounds up", "", line("1", "1000.40", "21%"), "604.98", "1210.48 0.50 1210.98 606.00"},
		{"whole amount due", "", line("1", "1000.00", "21%"), "605.00", "1210.00 0.00 1210.00 605.00"},
		{"negative half a unit rounds away from zero", "", line("-1", "83.06", "21%"), "", "-100.50 -0.50 -101.00 -101.00"},
		{"EUR from Germany", `, "$regime": "DE", "currency": "EUR", "supplier": {"name": "Muster GmbH"}, "customer": {"name": "Kunde GmbH"}`, line("1", "100.40", "19%"), "50.10", "119.48 -0.38 119.10 69.00"},
		{"USD from the United States", `, "$regime": "US", "currency": "USD", "supplier": {"name": "Acme Inc."}, "customer": {"name": "Client LLC"}`, `{"quantity": "1", "item": {"name": "Service", "price": "100.40"}}`, "50.10", "100.40 -0.30 100.10 50.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			extra := tc.extra
			if tc.advance != "" {
				extra += `, "payment": {"advances": [{"description": "Záloha", "amount": "` + tc.advance + `"}]}`
			}
			tot := calculate(t, invoice(extra, tc.lines), Options{RoundTotal: true, Validate: true}).Invoice.Totals
			rounding, due := num.MakeAmount(0, 2), tot.Payable
			if tot.Rounding != nil {
				rounding = *tot.Rounding
			}
			if tot.Due != nil {
				due = *tot.Due
			}
			if got := amounts(tot.TotalWithTax, rounding, tot.Payable, due); got != tc.want {
				t.Fatalf("total, rounding, payable and due %s, want %s", got, tc.want)
			}
		})
	}
}

func TestRecalculatingARoundedDocumentReplacesItsRounding(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, advance, want string }{
		{"same amount due", "605.30", "-0.18 1210.30 605.00"},
		{"amount due became whole", "605.48", "0 1210.48 605.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			extra := `, "totals": {"rounding": "-0.48"}, "payment": {"advances": [{"description": "Záloha", "amount": "` + tc.advance + `"}]}`
			tot := calculate(t, invoice(extra, line("1", "1000.40", "21%")), Options{RoundTotal: true, Validate: true}).Invoice.Totals
			rounding := "0"
			if tot.Rounding != nil {
				rounding = tot.Rounding.String()
			}
			if got := rounding + " " + amounts(tot.Payable, *tot.Due); got != tc.want {
				t.Fatalf("rounding, payable and due %s, want %s", got, tc.want)
			}
		})
	}
}

func TestLeavesAWholeTotalUnrounded(t *testing.T) {
	t.Parallel()
	if tot := calculate(t, invoice("", line("2", "50", "21%")), Options{RoundTotal: true}).Invoice.Totals; tot.Rounding != nil {
		t.Fatalf("rounding %s", tot.Rounding)
	}
}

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

func TestRoundsTheBaseAndLeavesTheVATAsTheRestOfAGrossLine(t *testing.T) {
	t.Parallel()
	c := calculate(t, invoice(`, "tax": {"prices_include": "VAT"}`, line("1", "0.14", "12%")), Options{})
	if l := c.Lines[0]; amounts(l.Sum, l.Total) != "0.13 0.14" {
		t.Fatalf("net lines %+v", c.Lines)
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

func TestCalculatesADraftWithoutValidatingIt(t *testing.T) {
	t.Parallel()
	c := calculate(t, json.RawMessage(`{"$schema": "https://gobl.org/draft-0/bill/invoice", "$regime": "CZ",
		"issue_date": "2026-12-01", "supplier": {"name": "Jan Novák"}, "lines": [`+line("2", "50", "21%")+`]}`), Options{})
	if c.Invoice.Totals.Payable.String() != "121.00" {
		t.Fatalf("totals %+v", c.Invoice.Totals)
	}
}

func TestRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		doc     json.RawMessage
		opts    Options
		refused bool
		msg     string
	}{
		{name: "a document that fails its regime", doc: json.RawMessage(strings.Replace(string(invoice("", line("1", "100", "21%"))), "12345679", "12345678", 1)),
			opts: Options{Validate: true}, refused: true},
		{name: "unit names that do not match the lines", doc: invoice("", line("1", "100", "21%")),
			opts: Options{UnitNames: []string{"ks", "h"}}, msg: "unit_names do not match the lines"},
		{name: "an empty document", doc: json.RawMessage(`{"$schema": "https://gobl.org/draft-0/bill/invoice", "$regime": "CZ"}`), opts: Options{Validate: true}, refused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := CalculateOwned(decoded(t, tc.doc), tc.opts)
			var input *InputError
			var refused *RefusedError
			switch {
			case tc.refused && !errors.As(err, &refused):
				t.Fatalf("err %v, want a refusal", err)
			case !tc.refused && (!errors.As(err, &input) || input.Message != tc.msg):
				t.Fatalf("err %v, want %s", err, tc.msg)
			}
		})
	}
}

func czechUnits(country, name string) (cbc.Key, bool) {
	if country != "CZ" || name != "ks" {
		return "", false
	}
	return "piece", true
}

func TestSetsTheUnitsOfTheLinesFromTheirNames(t *testing.T) {
	t.Parallel()
	withUnit := `{"quantity": "1", "item": {"name": "Služba", "price": "100", "unit": "h"}, "taxes": [{"cat": "VAT", "percent": "21%"}]}`
	for _, tc := range []struct {
		name  string
		doc   json.RawMessage
		names []string
		want  string
	}{
		{name: "a name the country knows", doc: invoice("", line("1", "100", "21%")), names: []string{"ks"}, want: "piece"},
		{name: "a name it does not know", doc: invoice("", line("1", "100", "21%")), names: []string{"balík"}, want: ""},
		{name: "a line with a unit already", doc: invoice("", withUnit), names: []string{"ks"}, want: "h"},
		{name: "the regime from the supplier", doc: json.RawMessage(strings.Replace(string(invoice("", line("1", "100", "21%"))), `"$regime": "CZ",`, "", 1)),
			names: []string{"ks"}, want: "piece"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			inv, err := PrepareOwned(decoded(t, tc.doc), Options{UnitNames: tc.names, UnitKey: czechUnits})
			if err != nil {
				t.Fatal(err)
			}
			if got := inv.Lines[0].Item.Unit.String(); got != tc.want {
				t.Fatalf("unit %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRefusesAnInvalidDocument(t *testing.T) {
	t.Parallel()
	var input *InputError
	if _, err := Prepare(json.RawMessage(`"notjson"`), Options{}); !errors.As(err, &input) || input.Message != "invalid invoice" {
		t.Fatalf("err %v, want invalid invoice", err)
	}
}

func TestTakesTheRegimeFromTheSupplier(t *testing.T) {
	t.Parallel()
	inv := decoded(t, invoice("", line("1", "100", "21%")))
	inv.Regime = tax.Regime{}
	prepared, err := PrepareOwned(inv, Options{UnitNames: []string{"ks"}, UnitKey: czechUnits})
	if err != nil {
		t.Fatal(err)
	}
	if prepared.GetRegime() != "CZ" || prepared.Lines[0].Item.Unit != "piece" {
		t.Fatalf("regime %q, unit %q", prepared.GetRegime(), prepared.Lines[0].Item.Unit)
	}
}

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

func TestPaymentMatch(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		amount, limit  string
		match, covered bool
	}{
		{"-100", "0", true, true}, {"-98.01", "1.99", true, true}, {"98.01", "0", false, false}, {"98", "1.99", false, false}, {"102", "1.99", false, true},
		{"99.50", "0.50", true, true}, {"99.49", "0.50", false, false},
	} {
		p := PaymentMatch{Amount: decimal.MustParse(tc.amount), Remaining: decimal.Int(100), AdjustmentLimit: decimal.MustParse(tc.limit)}
		if p.Matches() != tc.match || p.Covers() != tc.covered {
			t.Errorf("%+v got %v %v", tc, p.Matches(), p.Covers())
		}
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
