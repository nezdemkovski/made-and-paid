package reports

import "time"

func CurrentPeriodNo(month time.Month, period Period) int {
	switch period {
	case Months:
		return int(month)
	case Quarters:
		return (int(month) + monthsPerQuarter - 1) / monthsPerQuarter
	}
	return 1
}
