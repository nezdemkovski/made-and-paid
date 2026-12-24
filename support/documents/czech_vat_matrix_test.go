package documents_test

import (
	"context"
	"encoding/xml"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/documents"
	"app/support/tax/countries/cz/isdoc"
)

func czechInvoice(lines ...models.DocumentLine) documents.Calculation {
	issued, _ := date.Parse("2026-12-01")
	return documents.Calculation{
		IssuedOn: issued, Number: new("2026-001"), Regime: "CZ", Currency: "CZK", Supplier: payer,
		Client: &models.PartySnapshot{Name: "Buyer", Country: new("CZ")}, ChargeVat: true, Validate: true,
		Lines: lines, VatPriceMode: models.VatPriceWithoutVat,
	}
}

func applyCzechDiscount(t *testing.T, ctx context.Context, c documents.Calculation, percent int64) documents.Calculation {
	t.Helper()
	discount, err := documents.DiscountLines(ctx, documents.Discount{
		Regime: c.Regime, IssuedOn: c.IssuedOn, Currency: c.Currency, ChargeVat: c.ChargeVat, Lines: c.Lines, Percent: numeric.FromInt(percent),
	})
	if err != nil {
		t.Fatal(err)
	}
	c.Lines = append(c.Lines, discount...)
	return c
}

type isdocAmounts struct {
	Kind       string `xml:"DocumentType"`
	Tax        string `xml:"TaxTotal>TaxAmount"`
	Gross      string `xml:"LegalMonetaryTotal>TaxInclusiveAmount"`
	Claimed    string `xml:"LegalMonetaryTotal>AlreadyClaimedTaxInclusiveAmount"`
	Adjustment string `xml:"LegalMonetaryTotal>PayableRoundingAmount"`
	Due        string `xml:"LegalMonetaryTotal>PayableAmount"`
}

func exportedAmounts(t *testing.T, ctx context.Context, c documents.Calculation) (isdocAmounts, []byte) {
	t.Helper()
	file, err := documents.Export(ctx, c, "isdoc")
	if err != nil {
		t.Fatal(err)
	}
	var amounts isdocAmounts
	if err := xml.Unmarshal(file.Data, &amounts); err != nil {
		t.Fatal(err)
	}
	return amounts, file.Data
}

func TestCzechDiscountAndTaxedAdvanceRoundOnlyTheOutstandingBalance(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	for _, tc := range []struct {
		name              string
		mode              models.VatPriceMode
		standard, reduced string
	}{
		{"net", models.VatPriceWithoutVat, "100", "100"},
		{"gross", models.VatPriceFromTotalWithVat, "121", "112"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := czechInvoice(discountLine("1", tc.standard, "21"), discountLine("1", tc.reduced, "12"))
			c.VatPriceMode = tc.mode
			c = applyCzechDiscount(t, ctx, c, 10)
			c.Advances = []models.InvoiceAdvance{{Number: new("A-01"), Total: numeric.MustParse("60.50"), VatRows: []models.AdvanceVatRow{{
				Rate: numeric.FromInt(21), Base: numeric.FromInt(50), Vat: numeric.MustParse("10.50"), BaseLocal: numeric.FromInt(50), VatLocal: numeric.MustParse("10.50"),
			}}}}
			for _, round := range []bool{false, true} {
				c.RoundTotal = round
				got, err := documents.Calculate(ctx, c)
				if err != nil {
					t.Fatal(err)
				}
				if got.Subtotal.String() != "180.00" || got.VatTotal.String() != "29.70" || got.AdvancesTotal.String() != "60.50" {
					t.Fatalf("discounted totals %+v", got)
				}
				rows := got.VatRowsAfterAdvances
				if len(rows) != 2 || rows[0].Rate.String() != "21" || rows[0].Base.String() != "40.00" || rows[0].Vat.String() != "8.40" || rows[1].Rate.String() != "12" || rows[1].Base.String() != "90.00" || rows[1].Vat.String() != "10.80" {
					t.Fatalf("remaining VAT by rate %+v", rows)
				}
				adjustment, total, due := "0.00", "209.70", "149.20"
				if round {
					adjustment, total, due = "-0.20", "209.50", "149.00"
				}
				if got.Rounding.String() != adjustment || got.Total.String() != total || got.Payable.String() != due {
					t.Fatalf("round=%t: %+v", round, got)
				}
				want := isdocAmounts{Kind: "1", Tax: "29.70", Gross: "209.70", Claimed: "60.50", Adjustment: adjustment, Due: due}
				if xml, _ := exportedAmounts(t, ctx, c); xml != want {
					t.Fatalf("round=%t: ISDOC %+v, want %+v", round, xml, want)
				}
			}
		})
	}
}

func TestCzechDiscountRefundUsesTheMostRecentExcessAdvanceRate(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	c := czechInvoice(discountLine("1", "200", "21"))
	c.Currency = "EUR"
	c.ExchangeRate = numeric.FromInt(26)
	c = applyCzechDiscount(t, ctx, c, 25)
	for _, fx := range []int64{24, 25} {
		c.Advances = append(c.Advances, models.InvoiceAdvance{Total: numeric.FromInt(121), ExchangeRate: numeric.FromInt(fx), VatRows: []models.AdvanceVatRow{{
			Rate: numeric.FromInt(21), Base: numeric.FromInt(100), Vat: numeric.FromInt(21), BaseLocal: numeric.FromInt(100 * fx), VatLocal: numeric.FromInt(21 * fx),
		}}})
	}
	got, err := documents.Calculate(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	rows := got.VatRowsAfterAdvances
	if got.Payable.String() != "-60.50" || len(rows) != 1 || rows[0].Base.String() != "-50.00" || rows[0].Vat.String() != "-10.50" || rows[0].BaseLocal.String() != "-1250.00" || rows[0].VatLocal.String() != "-262.50" {
		t.Fatalf("EUR refund %s, settlement %+v", got.Payable, rows)
	}
	if xml, _ := exportedAmounts(t, ctx, c); xml.Claimed != "5929.00" || xml.Due != "-1512.50" || xml.Gross != "4416.50" || xml.Tax != "766.50" {
		t.Fatalf("settled CZK amounts %+v", xml)
	}
}

func TestCzechCreditForAPostSupplyDiscountPreservesBothVatRates(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	original := czechInvoice(discountLine("1", "100", "21"), discountLine("1", "100", "12"))
	discounted := applyCzechDiscount(t, ctx, original, 10)
	credit := czechInvoice(discounted.Lines[len(original.Lines):]...)
	credit.IssuedOn, _ = date.Parse("2026-12-10")
	credit.Number = new("C-001")
	credit.Type = models.DocumentTypeCorrection
	credit.Corrects = &documents.Corrected{Number: original.Number, IssuedOn: original.IssuedOn, Reason: new("Price reduction")}
	got, err := documents.Calculate(ctx, credit)
	if err != nil {
		t.Fatal(err)
	}
	if got.Subtotal.String() != "-20.00" || got.VatTotal.String() != "-3.30" || got.Payable.String() != "-23.30" {
		t.Fatalf("correction %+v", got)
	}
	xml, raw := exportedAmounts(t, ctx, credit)
	if xml.Kind != "2" || xml.Tax != "3.30" || xml.Gross != "23.30" || xml.Due != "23.30" {
		t.Fatalf("credit XML %+v", xml)
	}
	imported, ok := isdoc.Parse(raw)
	if !ok || imported.Total == nil || imported.VatTotal == nil || imported.Total.String() != "-23.30" || imported.VatTotal.String() != "-3.30" {
		t.Fatalf("reimported credit %+v", imported)
	}
}
