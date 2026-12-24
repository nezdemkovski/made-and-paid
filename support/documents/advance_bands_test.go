package documents

import (
	"testing"

	"go.laravel.com/numeric"

	"app/models"
)

func TestRemainingAdvanceBandsSubtractPriorGrossOnlyAtMatchingRates(t *testing.T) {
	n := numeric.MustParse
	original := []models.VatRow{{Rate: n("12"), Base: n("2000"), Vat: n("240")}, {Rate: n("21"), Base: n("100"), Vat: n("21")}}
	previous := make([]models.Invoice, 2)
	for i := range previous {
		previous[i].VatRows.V = []models.VatRow{{Rate: n("12.00"), Base: n("500"), Vat: n("60")}}
	}
	rows, ok := RemainingAdvanceBands(original, previous, nil, n("100"))
	if !ok || len(rows) != 2 || !rows[0].Base.Equal(n("1120")) || !rows[0].Vat.IsZero() || !rows[1].Base.Equal(n("121")) {
		t.Fatalf("remaining balances: %v", rows)
	}
	for _, c := range []struct {
		rate, payment string
		want          bool
	}{{"12", "1120", true}, {"12", "1120.01", false}, {"15", "1", false}, {"21", "121", true}} {
		rate := n(c.rate)
		rows, ok := RemainingAdvanceBands(original, previous, &rate, n(c.payment))
		if ok != c.want || ok && (len(rows) != 1 || !rows[0].Rate.Equal(rate)) || !ok && rows != nil {
			t.Errorf("%+v: got %v, %v", c, rows, ok)
		}
	}
	if !original[0].Base.Equal(n("2000")) || !original[0].Vat.Equal(n("240")) {
		t.Fatal("original VAT breakdown changed")
	}
}
