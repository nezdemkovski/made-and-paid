package documents_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/apierr"
	"app/support/documents"
)

func discountLine(quantity, price, rate string) models.DocumentLine {
	return models.DocumentLine{Name: "Položka", Quantity: numeric.MustParse(quantity), UnitPrice: numeric.MustParse(price), VatRate: numeric.MustParse(rate)}
}

func TestADiscountIsALinePerVatRateOfTheEnteredPrices(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	tests := []struct {
		name      string
		lines     []models.DocumentLine
		chargeVat bool
		percent   string
		language  models.Language
		want      string
	}{
		{name: "one line per rate, highest first", chargeVat: true, percent: "10", language: models.LanguageCzech,
			lines: []models.DocumentLine{discountLine("2", "500", "21"), discountLine("1", "300", "12")},
			want:  "Sleva 10 % (DPH 21 %) 1 × -100.00 @ 21 | Sleva 10 % (DPH 12 %) 1 × -30.00 @ 12"},
		{name: "15 % over 21, 12 and 0 %, split per rate", chargeVat: true, percent: "15", language: models.LanguageCzech,
			lines: []models.DocumentLine{discountLine("3", "1000", "21"), discountLine("2", "250.555", "12"), discountLine("1", "99.9", "0")},
			want:  "Sleva 15 % (DPH 21 %) 1 × -450.00 @ 21 | Sleva 15 % (DPH 12 %) 1 × -75.17 @ 12 | Sleva 15 % (DPH 0 %) 1 × -14.99 @ 0"},
		{name: "15 % of a non-payer's invoice", percent: "15", language: models.LanguageCzech,
			lines: []models.DocumentLine{discountLine("2.5", "123.456", "0"), discountLine("0.333", "99.99999", "0"), discountLine("3", "19.99", "0")},
			want:  "Sleva 15 % 1 × -60.29 @ 0"},
		{name: "the document's language and a fraction", chargeVat: true, percent: "12.5", language: models.LanguageEnglish,
			lines: []models.DocumentLine{discountLine("1", "1000", "21"), discountLine("1", "0", "12")},
			want:  "Discount 12.5 % 1 × -125.00 @ 21"},
		{name: "German", chargeVat: true, percent: "7.5", language: models.LanguageGerman,
			lines: []models.DocumentLine{discountLine("1", "200", "21")},
			want:  "Rabatt 7,5 % 1 × -15.00 @ 21"},
		{name: "nothing to discount", chargeVat: true, percent: "10", language: models.LanguageSlovak, want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := documents.DiscountLines(ctx, documents.Discount{
				Currency: "CZK", Language: tc.language, Lines: tc.lines, ChargeVat: tc.chargeVat, Percent: numeric.MustParse(tc.percent),
			})
			if err != nil {
				t.Fatal(err)
			}
			parts := []string{}
			for _, l := range got {
				parts = append(parts, fmt.Sprintf("%s %s × %s @ %s", l.Name, l.Quantity, l.UnitPrice, l.VatRate))
			}
			if s := strings.Join(parts, " | "); s != tc.want {
				t.Errorf("discount %q", s)
			}
		})
	}
}

func TestADiscountIsAboveZeroAndAtMostAHundredPercent(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	for _, percent := range []string{"0", "-5", "100.01", "1000000000000000000"} {
		_, err := documents.DiscountLines(ctx, documents.Discount{
			Currency: "CZK", Lines: []models.DocumentLine{discountLine("1", "100", "21")}, ChargeVat: true, Percent: numeric.MustParse(percent),
		})
		if !errors.Is(err, documents.ErrDiscountPercent) {
			t.Errorf("%s %%: %v", percent, err)
		}
	}
}

func TestDiscountRefusesInvalidLineAmountsAndMissingCurrency(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	d := documents.Discount{Currency: "CZK", Lines: []models.DocumentLine{discountLine("1", "100", "21")}, ChargeVat: true, Percent: numeric.FromInt(10)}
	d.Lines[0].UnitPrice = numeric.MustParse("1000000000000000000")
	lines, err := documents.DiscountLines(ctx, d)
	if lines != nil || err == nil || err.Error() != "money: amount 1000000000000000000: amount '1000000000000000000' has too many digits (19), maximum is 18" {
		t.Fatalf("price overflow: %v, %v", lines, err)
	}
	d.Lines[0].UnitPrice = numeric.FromInt(100)
	d.Currency = ""
	lines, err = documents.DiscountLines(ctx, d)
	var problem *apierr.Error
	if lines != nil || !errors.As(err, &problem) || problem.Code != "DOCUMENT_INVALID" {
		t.Fatalf("missing currency: %v, %v", lines, err)
	}
}
