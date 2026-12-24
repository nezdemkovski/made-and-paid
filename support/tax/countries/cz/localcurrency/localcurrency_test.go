package localcurrency_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	"app/support/tax/countries/cz/localcurrency"
	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/documents"
)

const parties = `"supplier": {"name": "Parita plátce s.r.o.", "tax_id": {"country": "CZ", "code": "87654326"}},
	"customer": {"name": "Asseco Central Europe, a.s.", "tax_id": {"country": "CZ", "code": "24680133"}}`

func invoice(extra string, lines ...string) json.RawMessage {
	return json.RawMessage(`{"$schema": "https://gobl.org/draft-0/bill/invoice", "$regime": "CZ", "issue_date": "2024-10-07",
		"currency": "EUR", "tax": {"rounding": "currency"` + extra + `}, ` + parties + `, "lines": [` + strings.Join(lines, ",") + `]}`)
}

func line(qty, price, taxes string) string {
	return `{"quantity": "` + qty + `", "item": {"name": "Služba", "price": "` + price + `"}` + taxes + `}`
}

func vat(percent string) string { return `, "taxes": [{"cat": "VAT", "percent": "` + percent + `"}]` }

type rate struct{ base, amount string }

func TestConvertsEachRatesBaseAndTakesTheVATFromIt(t *testing.T) {
	t.Parallel()
	reverseCharge := `, "taxes": [{"cat": "VAT", "key": "reverse-charge"}]`
	for _, tc := range []struct {
		name              string
		doc               json.RawMessage
		opts              documents.Options
		rates             []rate
		sum, tax, payable string
	}{
		{
			name: "vat-eur: 21 % and 12 % at 25.03",
			doc:  invoice("", line("3", "33.333", vat("21%")), line("1", "0.505", vat("12%")), line("2", "10.125", vat("21%"))),
			opts: documents.Options{ExchangeRate: num.MakeAmount(2503, 2)}, rates: []rate{{"3009.86", "632.07"}, {"12.77", "1.53"}},
			sum: "3022.63", tax: "633.60", payable: "3656.23",
		},
		{
			name: "inv-eur-rounded: no VAT, the whole-euro rounding converted",
			doc:  invoice("", line("3", "33.333", ""), line("1", "0.505", ""), line("2", "10.125", "")),
			opts: documents.Options{ExchangeRate: num.MakeAmount(24415, 3), RoundTotal: true},
			sum:  "2948.36", tax: "0.00", payable: "2954.22",
		},
		{
			name: "reverse charge: the base converted, no VAT",
			doc:  invoice(`, "tags": ["reverse-charge"]`, line("1", "500.50", reverseCharge)),
			opts: documents.Options{ExchangeRate: num.MakeAmount(2503, 2)}, rates: []rate{{"12527.52", "0.00"}},
			sum: "12527.52", tax: "0.00", payable: "12527.52",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			inv, err := documents.Prepare(tc.doc, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			got, err := localcurrency.Totals(inv, currency.CZK)
			if err != nil {
				t.Fatal(err)
			}
			if have := []string{got.Sum.String(), got.Tax.String(), got.Payable.String()}; strings.Join(have, " ") != tc.sum+" "+tc.tax+" "+tc.payable {
				t.Errorf("sum, tax, payable %v, want %s %s %s", have, tc.sum, tc.tax, tc.payable)
			}
			if len(tc.rates) == 0 {
				if got.Taxes != nil {
					t.Errorf("taxes %+v, want none", got.Taxes)
				}
				return
			}
			rows := got.Taxes.Category(tax.CategoryVAT).Rates
			if len(rows) != len(tc.rates) {
				t.Fatalf("%d rates, want %d", len(rows), len(tc.rates))
			}
			for i, want := range tc.rates {
				if rows[i].Base.String() != want.base || rows[i].Amount.String() != want.amount {
					t.Errorf("rate %d: %s %s, want %s %s", i, rows[i].Base, rows[i].Amount, want.base, want.amount)
				}
			}
		})
	}
}

func TestSettlementRoundsTaxOnTheConvertedBalanceForEachBand(t *testing.T) {
	t.Parallel()
	inv, err := documents.Prepare(invoice("", line("1", "100", vat("21%"))), documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	row := func(rate int64, base string) country.VATRow {
		return country.VATRow{Rate: num.MakePercentage(rate, 2), Base: decimal.NewMoney(decimal.MustParse(base))}
	}
	advances := []country.Advance{
		{ExchangeRate: decimal.Int(25), Rows: []country.VATRow{row(21, "1.00")}},
		{ExchangeRate: decimal.Int(24), Rows: []country.VATRow{row(12, "1.00")}},
	}
	for _, tt := range []struct {
		amount, base, vat string
	}{
		{"0.10", "2.50", "0.53"},
		{"-0.10", "-2.50", "-0.53"},
	} {
		t.Run(tt.amount, func(t *testing.T) {
			t.Parallel()
			got, err := localcurrency.Settlement(inv, currency.CZK, row(21, tt.amount), advances)
			if err != nil {
				t.Fatal(err)
			}
			if got.Base.String() != tt.base || got.VAT.String() != tt.vat {
				t.Fatalf("got %s and %s, want %s and %s", got.Base, got.VAT, tt.base, tt.vat)
			}
		})
	}
}

func TestRefusesADocumentWithoutAnExchangeRate(t *testing.T) {
	t.Parallel()
	inv, err := documents.Prepare(invoice("", line("1", "100", vat("21%"))), documents.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := localcurrency.Totals(inv, currency.CZK); !errors.Is(err, localcurrency.ErrNoExchangeRate) {
		t.Fatalf("error %v, want ErrNoExchangeRate", err)
	}
}

func TestFixedGrossConvertsBeforeSplittingVatForChargesAndCredits(t *testing.T) {
	t.Parallel()
	for _, sign := range []string{"", "-"} {
		inv, err := documents.Prepare(invoice(`, "prices_include":"VAT"`, line("1", sign+"1", vat("21%"))), documents.Options{ExchangeRate: decimal.Int(25)})
		if err != nil {
			t.Fatal(err)
		}
		got, err := localcurrency.Totals(inv, currency.CZK)
		if err != nil || got.Sum.String() != sign+"20.66" || got.Tax.String() != sign+"4.34" || got.Payable.String() != sign+"25.00" {
			t.Fatalf("converted gross %+v, %v", got, err)
		}
	}
}

func TestLocalConversionRequiresCalculatedAmountsAndAQuoteEvenWithoutVAT(t *testing.T) {
	t.Parallel()
	inv, err := documents.Prepare(invoice("", line("1", "100", "")), documents.Options{})
	if err != nil {
		t.Fatal(err)
	}
	inv.Totals.Taxes = &tax.Total{}
	if _, err := localcurrency.Totals(inv, currency.CZK); !errors.Is(err, localcurrency.ErrNoExchangeRate) {
		t.Fatalf("uncovered net amount: %v", err)
	}
	inv.Totals.Total = decimal.Zero()
	adjustment := decimal.MustParse("-0.01")
	inv.Totals.Rounding = &adjustment
	if _, err := localcurrency.Totals(inv, currency.CZK); !errors.Is(err, localcurrency.ErrNoExchangeRate) {
		t.Fatalf("rounding without a quote: %v", err)
	}
	inv.Totals = nil
	if _, err := localcurrency.Totals(inv, currency.CZK); err == nil || err.Error() != "localcurrency: the invoice is not calculated" {
		t.Fatalf("uncalculated invoice: %v", err)
	}
}
