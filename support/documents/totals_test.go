package documents

import (
	"errors"
	"testing"

	"github.com/invopop/gobl/num"
	gobltax "github.com/invopop/gobl/tax"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/apierr"
	"app/support/tax/country"
	taxdocs "app/support/tax/documents"
)

func TestLocalTotalMustFitTheLocalCurrencyEvenWhenTheDocumentAllowsFinerPrecision(t *testing.T) {
	t.Parallel()
	input := Totals{Total: numeric.MustParse("1.234"), TotalLocal: numeric.MustParse("123.4")}
	_, err := scaledTotals(input, "KWD", "JPY")
	var problem *apierr.Error
	if !errors.As(err, &problem) || problem.Code != "DOCUMENT_PRECISION_INVALID" {
		t.Fatalf("fractional yen: %v", err)
	}
	input.TotalLocal = numeric.FromInt(123)
	got, err := scaledTotals(input, "KWD", "JPY")
	if err != nil || got.Total.String() != "1.234" || got.TotalLocal.String() != "123" {
		t.Fatalf("document total %s, local total %s, error %v", got.Total, got.TotalLocal, err)
	}
}

func rateTotal(percent int64, base int64) *gobltax.RateTotal {
	p := num.MakePercentage(percent, 2)
	return &gobltax.RateTotal{Percent: &p, Base: num.MakeAmount(base, 0)}
}

func TestLocalVATRowsAreMatchedByRate(t *testing.T) {
	t.Parallel()
	local := []*gobltax.RateTotal{rateTotal(12, 2441), rateTotal(21, 4882)}
	if l := matching(local, rateTotal(21, 200)); l == nil || l.Base.String() != "4882" {
		t.Fatalf("matched %+v", l)
	}
	if l := matching(local, rateTotal(0, 100)); l != nil {
		t.Fatalf("matched %+v", l)
	}
}

func TestSelfAssessmentReportsBothTaxesWithoutAddingThemToTheSupplierBalance(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	d := numeric.FromInt
	got, err := Calculate(ctx, Calculation{Regime: "CZ", Currency: "EUR", ExchangeRate: d(25), ChargeVat: true, SelfAssessed: true,
		Supplier: models.PartySnapshot{Name: "Seller", Country: new("DE")},
		Lines:    []models.DocumentLine{{Name: "Service", Quantity: d(1), UnitPrice: d(100), VatRate: d(21)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total.String() != "100.00" || got.Payable.String() != "100.00" || got.VatTotal.String() != "21.00" || got.TotalLocal.String() != "2500.00" || got.VatTotalLocal.String() != "525.00" {
		t.Fatalf("self-assessed totals %+v", got)
	}
}

func TestLocalGSTCannotSupplyVATAmountsAtTheSameRate(t *testing.T) {
	t.Parallel()
	gst := &gobltax.CategoryTotal{Code: gobltax.CategoryGST, Rates: []*gobltax.RateTotal{rateTotal(10, 250)}}
	calc := &taxdocs.Calculation{Foreign: true, Local: &country.LocalTotals{
		Taxes: &gobltax.Total{Categories: []*gobltax.CategoryTotal{gst}},
	}}
	if got := matching(localVATRates(calc), rateTotal(10, 100)); got != nil {
		t.Fatalf("matched a local GST amount as VAT: %+v", got)
	}
}
