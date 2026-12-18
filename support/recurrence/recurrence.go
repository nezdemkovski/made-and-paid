package recurrence

import (
	"regexp"
	"strconv"

	"go.laravel.com/date"

	"app/models"
)

type Schedule struct {
	Unit           models.RecurrenceUnit
	Count          int
	LastDayInMonth bool
	Day            int
}

func EndOfMonth(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}.AddMonths(1).AddDays(-1)
}

func EndOfPreviousMonth(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}.AddDays(-1)
}

func First(start date.Date, lastDayInMonth bool) date.Date {
	if lastDayInMonth {
		return EndOfMonth(start)
	}
	return start
}

func (s Schedule) Next(previous date.Date) date.Date {
	n := max(1, s.Count)
	if s.Unit == models.RecurrenceDay {
		return previous.AddDays(n)
	}
	next := previous.AddMonths(n)
	if s.LastDayInMonth {
		return EndOfMonth(next)
	}
	if s.Day > next.Day && previous == EndOfMonth(previous) {
		next.Day = min(s.Day, EndOfMonth(next).Day)
	}
	return next
}

func (s Schedule) Occurrence(start date.Date, n int) date.Date {
	if s.Day == 0 {
		s.Day = start.Day
	}
	d := First(start, s.LastDayInMonth)
	for range n {
		d = s.Next(d)
	}
	return d
}

var variable = regexp.MustCompile(`#([dmy])([+-]\d{1,3})?#`)

func FillDateVariables(text string, on date.Date) string {
	return variable.ReplaceAllStringFunc(text, func(match string) string {
		parts := variable.FindStringSubmatch(match)
		shift, _ := strconv.Atoi(parts[2])
		switch parts[1] {
		case "d":
			return strconv.Itoa(on.AddDays(shift).Day)
		case "m":
			return strconv.Itoa(int(on.AddMonths(shift).Month))
		}
		return strconv.Itoa(on.Year + shift)
	})
}

func FillLineVariables(lines []models.DocumentLine, on date.Date) []models.DocumentLine {
	filled := make([]models.DocumentLine, len(lines))
	for i, l := range lines {
		l.Name = FillDateVariables(l.Name, on)
		filled[i] = l
	}
	return filled
}

func FillOptional(text *string, on date.Date) *string {
	if text == nil {
		return nil
	}
	filled := FillDateVariables(*text, on)
	return &filled
}
