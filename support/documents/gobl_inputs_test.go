package documents

import (
	"testing"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/tax"
	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
)

func TestPrepaymentKeepsTheTaxPointAndMakesTheWholeBalanceDueOnTheDueDate(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	point, _ := date.Parse("2026-12-29")
	due, _ := date.Parse("2027-01-03")
	inv, err := toGobl(ctx, Calculation{
		Regime: "CZ", Currency: "CZK", Type: models.DocumentTypeTaxDocument,
		Supplier: models.PartySnapshot{Name: "Seller", Street: new("Národní"), Email: new("seller@example.org")},
		Lines:    []models.DocumentLine{{Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(100)}},
		Details:  &Details{TaxPointDate: &point, DueOn: &due},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !inv.HasTags(tax.TagPrepayment) || inv.OperationDate == nil || inv.OperationDate.String() != "2026-12-29" {
		t.Fatalf("tax document tags or tax point: %+v", inv)
	}
	terms := inv.Payment.Terms
	if terms == nil || len(terms.DueDates) != 1 || terms.DueDates[0].Date.String() != "2027-01-03" || terms.DueDates[0].Percent.String() != "100%" {
		t.Fatalf("payment terms %+v", terms)
	}
	seller := inv.Supplier
	if len(seller.Addresses) != 1 || seller.Addresses[0].Street != "Národní" || seller.Addresses[0].Number != "" || len(seller.Emails) != 1 || seller.Emails[0].Address != "seller@example.org" {
		t.Fatalf("seller %+v", seller)
	}
	if inv.Lines[0].Item.Name != "—" || inv.Lines[0].Item.Price.String() != "100" {
		t.Fatalf("unnamed item %+v", inv.Lines[0].Item)
	}
}

func TestEmptyCorrectionKeepsACreditReferenceAndSkipsZeroDeposits(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	inv, err := toGobl(ctx, Calculation{Regime: "CZ", Currency: "CZK", Type: models.DocumentTypeCorrection,
		Corrects: &Corrected{Reason: new("  Cancelled order  ")},
		Advances: []models.InvoiceAdvance{{}, {Total: numeric.FromInt(75)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if inv.Type != bill.InvoiceTypeCreditNote || len(inv.Preceding) != 1 || inv.Preceding[0].Code != "—" || inv.Preceding[0].Reason != "Cancelled order" {
		t.Fatalf("credit reference %s %+v", inv.Type, inv.Preceding)
	}
	if inv.Payment == nil || len(inv.Payment.Advances) != 1 || inv.Payment.Advances[0].Amount.String() != "75" {
		t.Fatalf("deposits %+v", inv.Payment)
	}
}

const tooLargeAmount = "money: amount 1000000000000000000: amount '1000000000000000000' has too many digits (19), maximum is 18"
const tooLargeRate = "money: rate 1000000000000000000: amount '1000000000000000000' has too many digits (19), maximum is 18"

func TestCalculationRejectsAnUnrepresentableLineOrPaymentBeforeComputingTotals(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	overflow := numeric.MustParse("1000000000000000000")
	for _, tc := range []struct {
		name   string
		change func(*Calculation)
		want   string
	}{
		{"quantity", func(c *Calculation) { c.Lines[0].Quantity = overflow }, tooLargeAmount},
		{"unit price", func(c *Calculation) { c.Lines[0].UnitPrice = overflow }, tooLargeAmount},
		{"VAT", func(c *Calculation) { c.Lines[0].VatRate = overflow }, tooLargeRate},
		{"deposit", func(c *Calculation) { c.Details = &Details{Deposits: overflow} }, tooLargeAmount},
		{"paid", func(c *Calculation) { c.Details = &Details{Paid: overflow} }, tooLargeAmount},
		{"advance", func(c *Calculation) { c.Advances = []models.InvoiceAdvance{{Total: overflow}} }, tooLargeAmount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Calculation{
				Regime: "CZ", Currency: "CZK", ChargeVat: true,
				Lines: []models.DocumentLine{{Name: "Service", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(100), VatRate: numeric.FromInt(21)}},
			}
			tc.change(&c)
			got, err := Calculate(ctx, c)
			if err == nil || err.Error() != tc.want || got.LineSummaries != nil || got.VatRows != nil {
				t.Fatalf("totals %+v, error %v", got, err)
			}
		})
	}
}
