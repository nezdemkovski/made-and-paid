package localcurrency_test

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/tax"

	"app/support/tax/countries/cz/localcurrency"
	"app/support/tax/decimal"
	"app/support/tax/documents"
)

func TestMixedRateCreditsReverseOriginalAmounts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		rounded  bool
		eur, czk string
	}{
		{false, "4.31", "107.95"},
		{true, "4.00", "100.19"},
	} {
		for _, sign := range []string{"", "-"} {
			data := invoice("", line("1", sign+"1.25", vat("21%")), line("1", sign+"2.50", vat("12%")))
			inv := new(bill.Invoice)
			if err := json.Unmarshal(data, inv); err != nil {
				t.Fatal(err)
			}
			if sign == "-" {
				inv.Type = bill.InvoiceTypeCreditNote
			}
			inv, err := documents.PrepareOwned(inv, documents.Options{ExchangeRate: decimal.MustParse("25.03"), RoundTotal: tc.rounded})
			if err != nil {
				t.Fatal(err)
			}
			local, err := localcurrency.Totals(inv, currency.CZK)
			if err != nil {
				t.Fatal(err)
			}
			if inv.Totals.Payable.String() != sign+tc.eur || local.Payable.String() != sign+tc.czk {
				t.Errorf("rounded %t: got EUR %s CZK %s, want EUR %s CZK %s", tc.rounded, inv.Totals.Payable, local.Payable, sign+tc.eur, sign+tc.czk)
			}
			got := map[string]rate{}
			for _, row := range local.Taxes.Category(tax.CategoryVAT).Rates {
				got[row.Percent.String()] = rate{row.Base.String(), row.Amount.String()}
			}
			want := map[string]rate{
				"21%": {sign + "31.29", sign + "6.57"},
				"12%": {sign + "62.58", sign + "7.51"},
			}
			if !maps.Equal(got, want) || local.Sum.String() != sign+"93.87" || local.Tax.String() != sign+"14.08" {
				t.Errorf("EUR %s: CZK bases and VAT %v (%s + %s), want %v (%s93.87 + %s14.08)", inv.Totals.Payable, got, local.Sum, local.Tax, want, sign, sign)
			}
		}
	}
}
