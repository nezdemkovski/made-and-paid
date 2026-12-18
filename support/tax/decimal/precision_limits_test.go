package decimal

import "testing"

func TestLimitsKeepTheBoundaryPrecisionOnEquality(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ amount, boundary string }{{"25", "25.00000"}, {"25.00000", "25.00"}, {"-0.500", "-0.50"}} {
		a, b := MustParse(tc.amount), MustParse(tc.boundary)
		if lo, hi := Min(a, b).String(), Max(a, b).String(); lo != tc.boundary || hi != tc.boundary {
			t.Errorf("%s at %s: min %s, max %s", tc.amount, tc.boundary, lo, hi)
		}
	}
}
