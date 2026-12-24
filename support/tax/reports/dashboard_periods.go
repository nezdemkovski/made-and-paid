package reports

import "time"

func DashboardPeriods(year int, month time.Month, period Period) []string {
	const count = 6
	step := 1
	switch period {
	case Years:
		step = monthsInYear
	case Quarters:
		step = monthsPerQuarter
	}
	keys := make([]string, count)
	for i := range keys {
		start := time.Date(year, month-time.Month(step*(count-1-i)), 1, 0, 0, 0, 0, time.UTC)
		keys[i] = keyOf(start.Format(time.DateOnly), period)
	}
	return keys
}
