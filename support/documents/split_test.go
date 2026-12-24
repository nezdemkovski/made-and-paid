package documents

import (
	"testing"

	"go.laravel.com/numeric"

	"app/models"
	taxdocs "app/support/tax/documents"
)

func TestInvalidPaymentOrBandReturnsNoPartialSplit(t *testing.T) {
	t.Parallel()
	d := numeric.FromInt
	payment := d(100)
	rows := []models.VatRow{{Rate: d(21), Base: d(100), Vat: d(21)}, {Rate: d(12), Base: d(100), Vat: d(12)}}
	if got, err := SplitPayment("CZK", payment, rows); err != nil || len(got) != 2 || got[0].Amount.String() != "51.93" || got[1].Amount.String() != "48.07" {
		t.Fatalf("valid split: %+v, %v", got, err)
	}
	overflow := numeric.MustParse("1000000000000000000")
	const cause = "money: amount 1000000000000000000: amount '1000000000000000000' has too many digits (19), maximum is 18"
	for _, tc := range []struct {
		field *numeric.Decimal
		value numeric.Decimal
		want  string
	}{
		{&payment, overflow, "documents: split amount: " + cause},
		{&rows[1].Base, overflow, cause},
		{&rows[1].Base, d(-100), taxdocs.ErrMixedRateSigns.Error()},
	} {
		original := *tc.field
		*tc.field = tc.value
		got, err := SplitPayment("CZK", payment, rows)
		*tc.field = original
		if got != nil || err == nil || err.Error() != tc.want {
			t.Errorf("split %+v, error %v, want %s", got, err, tc.want)
		}
	}
}
