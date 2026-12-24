package reports

import (
	"slices"
	"testing"
	"time"
)

func TestDashboardPeriodsCrossYearBoundariesInOrder(t *testing.T) {
	for period, want := range map[Period][]string{
		Months:   {"2025-08", "2025-09", "2025-10", "2025-11", "2025-12", "2026-01"},
		Quarters: {"2024-Q4", "2025-Q1", "2025-Q2", "2025-Q3", "2025-Q4", "2026-Q1"},
		Years:    {"2021", "2022", "2023", "2024", "2025", "2026"},
	} {
		if got := DashboardPeriods(2026, time.January, period); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", period, got, want)
		}
	}
}
