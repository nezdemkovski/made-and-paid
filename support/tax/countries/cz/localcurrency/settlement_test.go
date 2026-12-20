package localcurrency_test

import (
	"testing"

	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"

	"app/support/tax/countries/cz/localcurrency"
	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/documents"
)

func TestSettlementRefundAtAdvanceRate(t *testing.T) {
	t.Parallel()
	inv, err := documents.Prepare(invoice("", line("1", "100", vat("21%"))), documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	row := func(base, tax string) country.VATRow {
		return country.VATRow{Rate: num.MakePercentage(21, 2), Base: decimal.NewMoney(decimal.MustParse(base)), VAT: decimal.NewMoney(decimal.MustParse(tax))}
	}
	stored := []country.VATRow{row("2400.00", "504.00")}
	t.Run("refund exhausts the newest advance before using the earlier rate", func(t *testing.T) {
		advances := []country.Advance{
			{Rows: []country.VATRow{row("100.00", "21.00")}, ExchangeRate: decimal.Int(23)},
			{Rows: []country.VATRow{row("100.00", "21.00")}, LocalRows: stored, ExchangeRate: decimal.Int(24)},
		}
		got, err := localcurrency.Settlement(inv, currency.CZK, row("-150.00", "0"), advances)
		if err != nil {
			t.Fatal(err)
		}
		if got.Base.String() != "-3550.00" || got.VAT.String() != "-745.50" {
			t.Fatalf("refund across two advances: got %s + %s", got.Base, got.VAT)
		}
	})
	for _, tc := range []struct {
		balance   string
		local     []country.VATRow
		base, tax string
	}{
		{"-100.00", nil, "-2400.00", "-504.00"},
		{"-50.00", stored, "-1200.00", "-252.00"},
		{"-100.00", stored, "-2400.00", "-504.00"},
	} {
		advance := country.Advance{Rows: []country.VATRow{row("100.00", "21.00")}, LocalRows: tc.local, ExchangeRate: decimal.Int(24)}
		got, err := localcurrency.Settlement(inv, currency.CZK, row(tc.balance, "0"), []country.Advance{advance})
		if err != nil {
			t.Fatal(err)
		}
		if got.Base.String() != tc.base || got.VAT.String() != tc.tax {
			t.Errorf("balance %s, %d stored rows: got %s + %s, want %s + %s", tc.balance, len(tc.local), got.Base, got.VAT, tc.base, tc.tax)
		}
	}
}
