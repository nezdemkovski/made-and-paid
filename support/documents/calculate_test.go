package documents

import (
	"testing"

	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
)

func TestEmptyDraftUsesIssuerPrecisionOnlyForLocalTotals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ regime, local string }{{"CZ", "0.00"}, {"", "0"}} {
		got, err := Calculate(t.Context(), Calculation{Regime: tc.regime, Currency: "JPY"})
		if err != nil || got.Total.String() != "0" || got.TotalLocal.String() != tc.local || got.VatRows == nil || got.LineSummaries == nil {
			t.Errorf("issuer %q: totals %+v, error %v", tc.regime, got, err)
		}
	}
}

func TestInvalidExchangeRateRejectsTheEntireDocument(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	d := numeric.FromInt
	c := Calculation{Regime: "CZ", Currency: "EUR", ExchangeRate: d(25), Language: models.LanguageEnglish,
		Lines:    []models.DocumentLine{{Name: "Service", Quantity: d(1), UnitPrice: d(100)}},
		Advances: []models.InvoiceAdvance{{Total: d(10), ExchangeRate: d(25)}},
	}
	if got, err := Calculate(ctx, c); err != nil || got.Payable.String() != "90.00" {
		t.Fatalf("valid advance: %+v, %v", got, err)
	}
	const cause = "money: amount 1000000000000000000: amount '1000000000000000000' has too many digits (19), maximum is 18"
	for _, tc := range []struct {
		field *numeric.Decimal
		want  string
	}{
		{&c.ExchangeRate, "documents: exchange rate: " + cause},
		{&c.Advances[0].ExchangeRate, cause},
	} {
		*tc.field = numeric.MustParse("1000000000000000000")
		got, err := Calculate(ctx, c)
		*tc.field = d(25)
		if err == nil || err.Error() != tc.want || !got.Total.IsZero() || got.LineSummaries != nil {
			t.Errorf("got %+v, error %v, want %s", got, err, tc.want)
		}
	}
}
