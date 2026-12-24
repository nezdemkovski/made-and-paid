package reports

import (
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
)

func TestForecastWindowIncludesLeapDayAndTheFinalTwoDays(t *testing.T) {
	to, weeks := ForecastWindow(date.Date{Year: 2024, Month: time.February, Day: 8})
	want := []Span{
		{From: "2024-02-08", To: "2024-02-14"},
		{From: "2024-02-15", To: "2024-02-21"},
		{From: "2024-02-22", To: "2024-02-28"},
		{From: "2024-02-29", To: "2024-03-08"},
	}
	if to.String() != "2024-03-08" || !slices.Equal(weeks, want) {
		t.Fatalf("forecast ends %s with spans %v", to, weeks)
	}
}
