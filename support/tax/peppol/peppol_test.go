package peppol_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	"app/support/tax/countries/cz/localcurrency"
	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/documents"
	"app/support/tax/peppol"
)

func TestPeppolDiscountHasPositiveUnitPriceAndNegativeQuantity(t *testing.T) {
	t.Parallel()
	input := json.RawMessage(discountInvoice)
	inv, err := documents.Prepare(input, documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	out, err := peppol.WriteOwned(inv, country.FormatOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`>-1</cbc:InvoicedQuantity>`, `<cbc:PriceAmount currencyID="EUR">0.98</cbc:PriceAmount>`, `<cbc:TaxAmount currencyID="CZK">0.11</cbc:TaxAmount>`, `<cbc:PayableAmount currencyID="EUR">0.02</cbc:PayableAmount>`} {
		if !strings.Contains(string(out.Data), want) {
			t.Errorf("missing %s", want)
		}
	}
}

const discountInvoice = `{"$schema":"https://gobl.org/draft-0/bill/invoice","$regime":"CZ","currency":"EUR","issue_date":"2026-12-01","code":"F-1",
		"payment":{"terms":{"due_dates":[{"date":"2026-12-15","percent":"100%"}]}},
		"supplier":{"name":"Supplier","tax_id":{"country":"CZ","code":"12345679"},"addresses":[{"street":"A 1","locality":"Praha","code":"11000","country":"CZ"}]},
		"customer":{"name":"Customer","tax_id":{"country":"CZ","code":"09982434"},"addresses":[{"street":"B 2","locality":"Brno","code":"60200","country":"CZ"}]},
		"lines":[{"quantity":"1","item":{"name":"Service","price":"1.00"},"taxes":[{"cat":"VAT","percent":"21%"}]},
		{"quantity":"1","item":{"name":"Discount","price":"-0.98"},"taxes":[{"cat":"VAT","percent":"21%"}]}]}`

func TestCreditWithAndWithoutRoundingPreservesTheOriginalTaxSign(t *testing.T) {
	t.Parallel()
	input := strings.NewReplacer(`"code":"F-1"`, `"code":"C-1","type":"credit-note","preceding":[{"code":"F-1","issue_date":"2026-11-01"}]`, `"price":"-0.98"`, `"price":"-2.00"`).Replace(discountInvoice)
	for _, tc := range []struct {
		round bool
		due   string
	}{{false, "1.21"}, {true, "1.00"}} {
		inv, err := documents.Prepare([]byte(input), documents.Options{ExchangeRate: decimal.Int(25), RoundTotal: tc.round})
		if err != nil {
			t.Fatal(err)
		}
		file, err := peppol.WriteOwned(inv, country.FormatOptions{})
		if err != nil {
			t.Fatal(err)
		}
		got := string(file.Data)
		for _, want := range []string{"<CreditNote", `<cbc:TaxAmount currencyID="CZK">5.25</cbc:TaxAmount>`, `<cbc:TaxAmount currencyID="EUR">0.21</cbc:TaxAmount>`, `<cbc:PayableAmount currencyID="EUR">` + tc.due + `</cbc:PayableAmount>`} {
			if !strings.Contains(got, want) {
				t.Errorf("rounded=%t missing %s", tc.round, want)
			}
		}
		if strings.Contains(got, `<cbc:PayableRoundingAmount currencyID="EUR">-0.21</cbc:PayableRoundingAmount>`) != tc.round {
			t.Errorf("incorrect adjustment, rounded=%t", tc.round)
		}
	}
	inv, err := documents.Prepare([]byte(input), documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	inv.SetTags(tax.TagBypass)
	file, err := peppol.WriteOwned(inv, country.FormatOptions{})
	var refusal *documents.RefusedError
	if !errors.As(err, &refusal) || refusal.Err.Error() != "cannot invert an invoice with tag bypass" || len(file.Data) != 0 {
		t.Fatalf("bypassed credit %v, %d bytes", err, len(file.Data))
	}
}

func TestPeppolRefusesPartialRefundWithoutHistoricalQuoteOrMissingCustomerAddress(t *testing.T) {
	t.Parallel()
	inv, err := documents.Prepare([]byte(discountInvoice), documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	advance := country.Advance{Rows: []country.VATRow{{Rate: num.MakePercentage(21, 2), Base: decimal.NewMoney(decimal.Int(1)), VAT: decimal.NewMoney(decimal.MustParse("0.21"))}}}
	file, err := peppol.WriteOwned(inv, country.FormatOptions{Advances: []country.Advance{advance}})
	if !errors.Is(err, localcurrency.ErrNoExchangeRate) || len(file.Data) != 0 {
		t.Fatalf("missing advance quote %v, %d bytes", err, len(file.Data))
	}
	inv.Customer.Addresses = nil
	file, err = peppol.WriteOwned(inv, country.FormatOptions{})
	var refusal *documents.RefusedError
	if !errors.As(err, &refusal) || !strings.Contains(err.Error(), "BR-10") || len(file.Data) != 0 {
		t.Fatalf("missing address %v, %d bytes", err, len(file.Data))
	}
}

func TestPeppolRejectsUnquotedForeignUnitPricesBeforeSerializing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, input string
		round       bool
	}{
		{"invoice", discountInvoice, false},
		{"rounded credit", strings.NewReplacer(`"code":"F-1"`, `"code":"C-1","type":"credit-note","preceding":[{"code":"F-1","issue_date":"2026-11-01"}]`, `"price":"-0.98"`, `"price":"-2.00"`).Replace(discountInvoice), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv, err := documents.Prepare([]byte(tc.input), documents.Options{ExchangeRate: decimal.Int(25), RoundTotal: tc.round})
			if err != nil {
				t.Fatal(err)
			}
			inv.Lines[0].Item.Currency = "USD"
			file, err := peppol.WriteOwned(inv, country.FormatOptions{})
			if err == nil || !strings.Contains(err.Error(), "no exchange rate found from 'USD' to 'EUR'") || len(file.Data) != 0 {
				t.Fatalf("%v, %d bytes", err, len(file.Data))
			}
		})
	}
}
