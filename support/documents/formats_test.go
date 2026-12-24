package documents

import (
	"errors"
	"reflect"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/apierr"
)

func TestISDOCExportDoesNotEmitAPartialFileForInvalidInputs(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, _ := date.Parse("2026-11-20")
	overflow := numeric.MustParse("1000000000000000000")
	for _, tc := range []struct {
		name   string
		change func(*Calculation)
		want   string
	}{
		{"unit price", func(c *Calculation) { c.Lines[0].UnitPrice = overflow }, tooLargeAmount},
		{"exchange rate", func(c *Calculation) { c.ExchangeRate = overflow }, "documents: exchange rate: " + tooLargeAmount},
		{"advance rate", func(c *Calculation) { c.Advances[0].ExchangeRate = overflow }, tooLargeAmount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Calculation{
				Regime: "CZ", Currency: "CZK", Number: new("2026-42"), IssuedOn: issued,
				Supplier: models.PartySnapshot{Name: "Seller", Country: new("CZ")},
				Client:   &models.PartySnapshot{Name: "Buyer", Country: new("CZ")},
				Lines:    []models.DocumentLine{{Name: "Service", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(100)}},
				Advances: []models.InvoiceAdvance{{Total: numeric.FromInt(25), ExchangeRate: numeric.FromInt(1)}},
			}
			tc.change(&c)
			f, err := Export(ctx, c, "isdoc")
			if err == nil || err.Error() != tc.want || len(f.Data) != 0 || f.ContentType != "" {
				t.Fatalf("file %q, error %v", f.Data, err)
			}
		})
	}
}

func TestExportDistinguishesAnUnknownFormatFromAnUnpriceableDocument(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	c := Calculation{Lines: []models.DocumentLine{{Name: "Service", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(100)}}}
	file, err := Export(ctx, c, "unknown")
	if err == nil || err.Error() != "documents: no format unknown" || len(file.Data) != 0 {
		t.Fatalf("unknown format: %v", err)
	}
	file, err = Export(ctx, c, "isdoc")
	var problem *apierr.Error
	if len(file.Data) != 0 || !errors.As(err, &problem) || problem.Code != "DOCUMENT_INVALID" || !reflect.DeepEqual(problem.Extra["errors"], map[string][]string{"document": {"currency: missing or invalid"}}) {
		t.Fatalf("missing currency: %#v", problem)
	}
}
