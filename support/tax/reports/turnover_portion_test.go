package reports

import (
	"testing"

	"go.laravel.com/numeric"
)

func TestTurnoverPortionRequiresIncludedSignedSubtotal(t *testing.T) {
	for _, c := range []struct {
		class          *TurnoverClass
		subtotal, part string
		want           bool
	}{
		{new(TurnoverIncluded), "100", "100", true},
		{new(TurnoverIncluded), "-100", "-40", true},
		{new(TurnoverIncluded), "100", "100.01", false},
		{new(TurnoverIncluded), "-100", "-100.01", false},
		{new(TurnoverIncluded), "-100", "40", false},
		{new(TurnoverIncluded), "100", "0", false},
		{new(TurnoverExcluded), "100", "40", false},
		{nil, "100", "40", false},
	} {
		if got := ValidTurnoverPortion(c.class, numeric.MustParse(c.subtotal), numeric.MustParse(c.part)); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}
