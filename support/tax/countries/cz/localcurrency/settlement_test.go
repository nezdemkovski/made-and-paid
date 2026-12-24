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

func TestPartialGrossRefundConvertsAtThePaymentRateBeforeSplittingVat(t *testing.T) {
	t.Parallel()
	inv, err := documents.Prepare(invoice(`, "prices_include":"VAT"`, line("1", "1.21", vat("21%"))), documents.Options{ExchangeRate: decimal.Int(26)})
	if err != nil {
		t.Fatal(err)
	}
	row := func(base, vat string) country.VATRow {
		return country.VATRow{Rate: num.MakePercentage(21, 2), Base: decimal.NewMoney(decimal.MustParse(base)), VAT: decimal.NewMoney(decimal.MustParse(vat))}
	}
	advances := []country.Advance{{ExchangeRate: decimal.Int(25), Rows: []country.VATRow{row("1.83", "0.38")}}}
	got, err := localcurrency.Settlement(inv, currency.CZK, row("-0.83", "-0.17"), advances)
	if err != nil || got.Base.String() != "-20.66" || got.VAT.String() != "-4.34" {
		t.Fatalf("gross refund %+v, %v", got, err)
	}
}

func TestAccountingVATUsesHistoricalClaimsAndCurrentSettlement(t *testing.T) {
	t.Parallel()
	inv, err := documents.Prepare(invoice("", line("1", "1000", vat("21%"))), documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	row := func(base, tax int) country.VATRow {
		return country.VATRow{Rate: num.MakePercentage(21, 2), Base: decimal.NewMoney(decimal.Int(base)), VAT: decimal.NewMoney(decimal.Int(tax))}
	}
	advance := country.Advance{Rows: []country.VATRow{row(400, 84)}, LocalRows: []country.VATRow{row(9600, 2016)}, ExchangeRate: decimal.Int(24)}
	for _, tc := range []struct {
		advances []country.Advance
		want     string
	}{{nil, "5250.00"}, {[]country.Advance{advance}, "5166.00"}, {[]country.Advance{{Rows: advance.Rows}}, "5250.00"}} {
		got, err := localcurrency.AccountingVAT(inv, tc.advances)
		if err != nil || got.String() != tc.want {
			t.Errorf("tax %s, error %v, want %s", got, err, tc.want)
		}
	}
	inv.ExchangeRates = nil
	for _, a := range []country.Advance{advance, {Rows: advance.Rows}} {
		if _, err := localcurrency.AccountingVAT(inv, []country.Advance{a}); err != localcurrency.ErrNoExchangeRate {
			t.Errorf("missing quote: %v", err)
		}
	}
}

func TestPartialRefundCannotUseTheSupplyQuoteWhenTheAdvanceQuoteIsUnknown(t *testing.T) {
	t.Parallel()
	inv, err := documents.Prepare(invoice("", line("1", "50", vat("21%"))), documents.Options{ExchangeRate: decimal.Int(25)})
	if err != nil {
		t.Fatal(err)
	}
	rate := num.MakePercentage(21, 2)
	row := func(base int) country.VATRow {
		return country.VATRow{Rate: rate, Base: decimal.NewMoney(decimal.Int(base))}
	}
	advance := country.Advance{Rows: []country.VATRow{row(100)}, LocalRows: []country.VATRow{row(2400)}}
	if _, err := localcurrency.Settlement(inv, currency.CZK, row(-50), []country.Advance{advance}); err != localcurrency.ErrNoExchangeRate {
		t.Fatalf("refund without the original quote: %v", err)
	}
}
