package vat

import (
	"app/support/tax/country"
	"slices"
	"testing"
)

func TestRecapReviewUsesExportOrderAndKeepsCreditsInsidePositiveTotals(t *testing.T) {
	t.Parallel()
	sale := func(code, amount string) Document {
		return Document{Kind: Issued, Date: "2026-03-10", PartyCountry: "DE", PartyVatNo: "DE123456788", ReverseCharge: true, ReverseChargeCode: code, Rows: []Row{row(0, amount, "0")}}
	}
	goods := sale("0", "200")
	goods.Correction = true
	goods.AdjustmentNotifiedOn = "2026-03-11"
	credit := sale("0", "-50.01")
	credit.Correction = true
	credit.SupplyCount = 3
	docs := []Document{sale("3", "-100"), sale("1", "100"), credit, goods, sale("3", "100"), sale("2", "-10.99")}
	_, reviews := RecapitulativeWithReviews(docs)
	want := []country.VATRecapReview{
		{Row: 1, Code: "0", Count: 4, Value: 150, MissingNotification: true},
		{Row: 3, Code: "2", Count: 1, Value: -10},
		{Row: 4, Code: "3", Count: 2, Value: 0},
	}
	if !slices.Equal(reviews, want) {
		t.Fatalf("review rows %+v, want %+v", reviews, want)
	}
}
