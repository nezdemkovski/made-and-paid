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

func TestClampKeepsNegativeAmountsInsideSignedLimits(t *testing.T) {
	t.Parallel()
	lower, upper := MustParse("-1.00"), MustParse("1.00")
	for _, tc := range []struct{ raw, want string }{
		{"-1.0001", "-1.00"},
		{"-0.9999", "-0.9999"},
		{"1.0001", "1.00"},
	} {
		if got := Max(lower, Min(MustParse(tc.raw), upper)).String(); got != tc.want {
			t.Errorf("%s clamped to %s, want %s", tc.raw, got, tc.want)
		}
	}
}
