package emails

import (
	"time"
)

type Window struct {
	Enabled bool
	Since   string
	Until   string
}

const HalfHourPattern = `^([01]\d|2[0-3]):(00|30)$`

func NextSendTime(w Window, at time.Time, loc *time.Location) time.Time {
	if !w.Enabled {
		return at
	}
	local := at.In(loc)
	minutes := local.Hour()*60 + local.Minute()
	since, until := toMinutes(w.Since), toMinutes(w.Until)
	if minutes >= since && minutes < until {
		return at
	}
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	if minutes >= since {
		day = day.AddDate(0, 0, 1)
	}
	return time.Date(day.Year(), day.Month(), day.Day(), since/60, since%60, 0, 0, loc)
}

func toMinutes(hhmm string) int {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		return 0
	}
	return t.Hour()*60 + t.Minute()
}
