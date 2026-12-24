package decimal

import (
	"testing"

	"github.com/invopop/gobl/currency"
	"go.laravel.com/numeric"
)

func TestNumericConversionRoundsOnceAtTheChosenCurrencyScale(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		unit      currency.Code
		raw, want string
	}{
		{"KWD", "-1.2345", "-1.235"},
		{"JPY", "-1.5", "-2"},
		{"CZK", "1.00499", "1.00"},
		{"USD", "1.005", "1.01"},
	} {
		amount := FromNumeric(numeric.MustParse(tc.raw)).In(tc.unit).OrZero()
		got := NumericOf(&amount)
		if got == nil || got.String() != tc.want || amount.String() != tc.raw {
			t.Errorf("%s input %s, stored %v, want %s from %s", tc.unit, amount, got, tc.want, tc.raw)
		}
	}
}

func TestAbsentAndZeroBalancesRemainDistinctWhenStored(t *testing.T) {
	t.Parallel()
	zero := Money{}.In("KWD").OrZero()
	if got := NumericOf(&zero); got == nil || got.String() != "0.000" || NumericOf(nil) != nil {
		t.Fatalf("zero %v, absent %v", got, NumericOf(nil))
	}
}
