package vat

import "testing"

func TestPassengerCarPeriodIncludesBothBoundaryDays(t *testing.T) {
	t.Parallel()
	period := CarLimitPeriod()
	for _, tc := range []struct {
		day      string
		eligible bool
	}{
		{"2023-12-31", false}, {"2024-01-01", true},
		{"2026-12-31", true}, {"2027-01-01", false},
	} {
		if period.Contains(tc.day) != tc.eligible {
			t.Errorf("car eligibility on %s should be %t", tc.day, tc.eligible)
		}
	}
}
