package documents_test

import (
	"bytes"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/documents"
)

func TestCzechSettlementAfterThe2024RateChange(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	for _, tc := range []struct {
		name, issued, base, due string
		advances                [][3]int64
	}{
		{"GFR example 2 additional payment", "2024-05-20", "450000", "168000.00", [][3]int64{{15, 100000, 15000}, {15, 100000, 15000}, {12, 100000, 12000}}},
		{"GFR example 3 refund", "2024-02-29", "250000", "-167000.00", [][3]int64{{10, 200000, 20000}, {10, 100000, 10000}, {12, 100000, 12000}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := czechInvoice(discountLine("1", tc.base, "12"))
			c.IssuedOn, _ = date.Parse(tc.issued)
			c.Number = new("2024-001")
			for _, row := range tc.advances {
				rate, base, vat := numeric.FromInt(row[0]), numeric.FromInt(row[1]), numeric.FromInt(row[2])
				c.Advances = append(c.Advances, models.InvoiceAdvance{Total: numeric.FromInt(row[1] + row[2]), VatRows: []models.AdvanceVatRow{{Rate: rate, Base: base, Vat: vat, BaseLocal: base, VatLocal: vat}}})
			}
			got, err := documents.Calculate(ctx, c)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.LineSummaries) != 1 || got.LineSummaries[0].Base.Cmp(c.Lines[0].UnitPrice) != 0 || got.LineSummaries[0].WithVat.Cmp(got.Total) != 0 || c.Lines[0].VatRate.String() != "12" {
				t.Fatalf("source line or totals changed %+v, %+v", c.Lines, got.LineSummaries)
			}
			xml, _ := exportedAmounts(t, ctx, c)
			if got.Payable.String() != tc.due || xml.Due != tc.due {
				t.Errorf("invoice %s, ISDOC %s, want %s CZK, remaining rows %+v", got.Payable, xml.Due, tc.due, got.VatRowsAfterAdvances)
			}
		})
	}
}

func TestCzechMixedCorrectionIncreasesTheAmountDue(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	original := czechInvoice(discountLine("1", "100", "21"))
	c := applyCzechDiscount(t, ctx, original, 10)
	c.IssuedOn, _ = date.Parse("2026-12-10")
	c.Number = new("C-001")
	c.Type = models.DocumentTypeCorrection
	c.Corrects = &documents.Corrected{Number: original.Number, IssuedOn: original.IssuedOn, Reason: new("Added item with a discount")}
	got, err := documents.Calculate(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if got.Payable.String() != "108.90" {
		t.Fatalf("mixed correction %s", got.Payable)
	}
	xml, _ := exportedAmounts(t, ctx, c)
	if xml.Kind != "3" || xml.Due != "108.90" {
		t.Errorf("want a 108.90 debit, got %+v", xml)
	}
}

func TestCzechFixedGrossPriceConvertsWithoutChangingConsideration(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	c := czechInvoice(discountLine("1", "1", "21"))
	c.Currency = "EUR"
	c.VatPriceMode = models.VatPriceFromTotalWithVat
	c.ExchangeRate = numeric.FromInt(25)
	got, err := documents.Calculate(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	xml, _ := exportedAmounts(t, ctx, c)
	if xml.Tax != "4.34" || xml.Gross != "25.00" || xml.Due != "25.00" {
		t.Fatalf("local export %+v", xml)
	}
	if got.TotalLocal.String() != "25.00" || got.VatTotalLocal.String() != "4.34" {
		t.Errorf("fixed gross EUR 1.00 at 25 should give CZK 25.00 including 4.34 VAT, got %s including %s VAT", got.TotalLocal, got.VatTotalLocal)
	}
}

func TestCzechRateChangeKeepsUnrelatedAdvanceGroupsSeparate(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	d := numeric.FromInt
	for _, tc := range []struct {
		name string
		rows []models.AdvanceVatRow
		want string
	}{
		{"untaxed", nil, "112.00"},
		{"older reduced rate", []models.AdvanceVatRow{{Rate: d(15), Base: d(10), Vat: numeric.MustParse("1.50")}}, "112.30"},
		{"standard rate", []models.AdvanceVatRow{{Rate: d(21), Base: d(10), Vat: numeric.MustParse("2.10")}}, "112.00"},
		{"mixed supplies", []models.AdvanceVatRow{{Rate: d(15), Base: d(10), Vat: numeric.MustParse("1.50")}, {Rate: d(21), Base: d(10), Vat: numeric.MustParse("2.10")}}, "112.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := czechInvoice(discountLine("1", "100", "12"))
			c.Advances = []models.InvoiceAdvance{{VatRows: tc.rows}}
			for _, r := range tc.rows {
				c.Advances[0].Total = c.Advances[0].Total.Add(r.Base).Add(r.Vat)
			}
			if len(tc.rows) == 0 {
				c.Advances[0].Total = d(10)
			}
			c.Details = &documents.Details{TaxPointDate: &c.IssuedOn, Deposits: c.Advances[0].Total}
			got, err := documents.Calculate(ctx, c)
			if err != nil || got.Total.String() != tc.want {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestCzechRateChangeConvertsOnlyTheBalanceAtTheNewRate(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	d := numeric.FromInt
	c := czechInvoice(discountLine("1", "200", "12"))
	c.Currency = "EUR"
	c.ExchangeRate = d(25)
	c.IssuedOn, _ = date.Parse("2024-02-28")
	c.Advances = []models.InvoiceAdvance{{Total: d(115), ExchangeRate: d(24), VatRows: []models.AdvanceVatRow{{Rate: d(15), Base: d(100), Vat: d(15), BaseLocal: d(2400), VatLocal: d(360)}}}}
	got, err := documents.Calculate(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	rows := got.VatRowsAfterAdvances
	if len(rows) != 2 || !rows[0].BaseLocal.IsZero() || !rows[0].VatLocal.IsZero() || rows[1].BaseLocal.String() != "2500.00" || rows[1].VatLocal.String() != "300.00" || got.Payable.String() != "112.00" {
		t.Fatalf("settlement %+v", got)
	}
	xml, _ := exportedAmounts(t, ctx, c)
	if xml.Gross != "5560.00" || xml.Claimed != "2760.00" || xml.Due != "2800.00" {
		t.Fatalf("local export %+v", xml)
	}
}

func TestCzechGrossBalanceUsesTheAgreedPriceAfterAnAdvance(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	d := numeric.FromInt
	c := czechInvoice(discountLine("1", "2.21", "21"))
	c.Currency = "EUR"
	c.ExchangeRate = d(25)
	c.VatPriceMode = models.VatPriceFromTotalWithVat
	c.Advances = []models.InvoiceAdvance{{Total: numeric.MustParse("1.21"), ExchangeRate: d(24), VatRows: []models.AdvanceVatRow{{Rate: d(21), Base: d(1), Vat: numeric.MustParse("0.21"), BaseLocal: d(24), VatLocal: numeric.MustParse("5.04")}}}}
	got, err := documents.Calculate(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	rows := got.VatRowsAfterAdvances
	if len(rows) != 1 || rows[0].BaseLocal.String() != "20.66" || rows[0].VatLocal.String() != "4.34" || got.Payable.String() != "1.00" {
		t.Errorf("remaining gross %+v", got)
	}
	xml, _ := exportedAmounts(t, ctx, c)
	if xml.Gross != "54.04" || xml.Claimed != "29.04" || xml.Due != "25.00" {
		t.Errorf("local export %+v", xml)
	}
}

func TestCzechRateChangeRequiresACurrentSupplyAndConsistentAdvanceHistory(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	d := numeric.FromInt
	c := czechInvoice(discountLine("1", "100", "12"))
	advance := func(rate int64) models.InvoiceAdvance {
		return models.InvoiceAdvance{Total: d(100 + rate), VatRows: []models.AdvanceVatRow{{Rate: d(rate), Base: d(100), Vat: d(rate)}}}
	}
	for _, tc := range []struct {
		name, on string
		rates    []int64
		want     string
	}{
		{"prior tax point", "2023-12-31", []int64{15}, "112.00"},
		{"current tax point", "2024-01-01", []int64{15}, "115.00"},
		{"different historical supplies", "2024-01-01", []int64{15, 10}, "112.00"},
		{"unrelated later advance", "2024-01-01", []int64{15, 12, 21}, "112.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			on, _ := date.Parse(tc.on)
			c.TaxPointDate = &on
			c.Advances = nil
			for _, r := range tc.rates {
				c.Advances = append(c.Advances, advance(r))
			}
			got, err := documents.Calculate(ctx, c)
			if err != nil || got.Total.String() != tc.want {
				t.Fatalf("total %s, expected %s, err %v", got.Total, tc.want, err)
			}
		})
	}
}

func TestCzechRateChangePreservesAgreedGrossAndHistoricalRefunds(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	d := numeric.FromInt
	for _, tc := range []struct {
		name, quantity, price string
		gross                 bool
		due, tax              string
	}{
		{"net two units", "2", "100", false, "112.00", "27.00"},
		{"whole units and a fraction", "3", "75", false, "140.00", "30.00"},
		{"price includes tax", "1", "227", true, "112.00", "27.00"},
		{"gross refund", "1", "57.5", true, "-57.50", "7.50"},
		{"net refund", "2", "25", false, "-57.50", "7.50"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := czechInvoice(discountLine(tc.quantity, tc.price, "12"))
			if tc.gross {
				c.VatPriceMode = models.VatPriceFromTotalWithVat
			}
			c.Advances = []models.InvoiceAdvance{{Total: d(115), VatRows: []models.AdvanceVatRow{{Rate: d(15), Base: d(100), Vat: d(15), BaseLocal: d(100), VatLocal: d(15)}}}}
			got, err := documents.Calculate(ctx, c)
			if err != nil {
				t.Fatal(err)
			}
			xml, _ := exportedAmounts(t, ctx, c)
			if got.Payable.String() != tc.due || got.VatTotal.String() != tc.tax || xml.Due != tc.due || len(got.LineSummaries) != 1 || got.LineSummaries[0].WithVat.Cmp(got.Total) != 0 {
				t.Fatalf("due %s, tax %s, export %s, summary %+v", got.Payable, got.VatTotal, xml.Due, got.LineSummaries)
			}
		})
	}
}

func TestCzechGrossHalfHalerKeepsTheSameBaseInTheLineAndVATGroup(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	c := czechInvoice(discountLine("1", "0.14", "12"))
	c.VatPriceMode = models.VatPriceFromTotalWithVat
	got, err := documents.Calculate(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	xml, data := exportedAmounts(t, ctx, c)
	for _, field := range []string{"<LineExtensionAmount>0.12</LineExtensionAmount>", "<LineExtensionTaxAmount>0.02</LineExtensionTaxAmount>"} {
		if !bytes.Contains(data, []byte(field)) {
			t.Errorf("ISDOC missing %s", field)
		}
	}
	row := got.VatRows[0]
	if row.Base.String() != "0.12" || row.Vat.String() != "0.02" || row.Total.String() != "0.14" || got.LineSummaries[0].Base.Cmp(row.Base) != 0 || xml.Tax != "0.02" || xml.Gross != "0.14" || xml.Due != "0.14" {
		t.Fatalf("line %s, rate %+v, ISDOC %+v", got.LineSummaries[0].Base, row, xml)
	}
}

func TestForeignGrossLinesAllocateTheRoundedLocalVATOnce(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	c := czechInvoice(discountLine("1", "0.14", "12"), discountLine("1", "0.14", "12"))
	c.Currency = "EUR"
	c.VatPriceMode = models.VatPriceFromTotalWithVat
	c.ExchangeRate = numeric.FromInt(25)
	xml, data := exportedAmounts(t, ctx, c)
	if xml.Tax != "0.75" || xml.Gross != "7.00" {
		t.Fatal(xml)
	}
	for _, field := range []string{"<LineExtensionAmountCurr>0.12</LineExtensionAmountCurr>", "<LineExtensionAmountCurr>0.13</LineExtensionAmountCurr>", "<LineExtensionTaxAmount>0.38</LineExtensionTaxAmount>", "<LineExtensionTaxAmount>0.37</LineExtensionTaxAmount>"} {
		if !bytes.Contains(data, []byte(field)) {
			t.Errorf("missing %s", field)
		}
	}
}
