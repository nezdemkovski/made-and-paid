package reports

import "go.laravel.com/date"

func ForecastWindow(from date.Date) (date.Date, []Span) {
	const days, week = 30, 7
	to := from.AddDays(days - 1)
	weeks := make([]Span, days/week)
	for i := range weeks {
		start := from.AddDays(i * week)
		end := start.AddDays(week - 1)
		if i == len(weeks)-1 {
			end = to
		}
		weeks[i] = Span{From: start.String(), To: end.String()}
	}
	return to, weeks
}
