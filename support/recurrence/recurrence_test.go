package recurrence

import (
	"slices"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
)

func day(s string) date.Date {
	d, err := date.Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

func days(list ...date.Date) []string {
	out := make([]string, len(list))
	for i, d := range list {
		out[i] = d.String()
	}
	return out
}

func TestOccurrencesCountMonthsFromTheStartSoShortMonthsDoNotDrift(t *testing.T) {
	t.Parallel()
	monthly := Schedule{Unit: models.RecurrenceMonth, Count: 1}
	start := day("2027-01-31")

	got := days(monthly.Occurrence(start, 0), monthly.Occurrence(start, 1), monthly.Occurrence(start, 2))
	if want := []string{"2027-01-31", "2027-02-28", "2027-03-31"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestOccurrencesMoveToTheLastDayOfTheMonth(t *testing.T) {
	t.Parallel()
	quarterly := Schedule{Unit: models.RecurrenceMonth, Count: 3, LastDayInMonth: true}
	start := day("2027-04-10")

	got := days(quarterly.Occurrence(start, 0), quarterly.Occurrence(start, 1))
	if want := []string{"2027-04-30", "2027-07-31"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestOccurrencesStepDays(t *testing.T) {
	t.Parallel()
	weekly := Schedule{Unit: models.RecurrenceDay, Count: 7}

	if got := weekly.Occurrence(day("2027-12-28"), 1).String(); got != "2028-01-04" {
		t.Errorf("got %s", got)
	}
}

func TestNextStepsFromThePreviousOccurrenceBackToItsDay(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		schedule Schedule
		from     string
		want     []string
	}{
		{Schedule{Unit: models.RecurrenceMonth, Count: 1}, "2027-01-31", []string{"2027-02-28", "2027-03-28"}},
		{Schedule{Unit: models.RecurrenceMonth, Count: 1, Day: 31}, "2027-01-31", []string{"2027-02-28", "2027-03-31"}},
		{Schedule{Unit: models.RecurrenceMonth, Count: 1, Day: 30}, "2027-01-30", []string{"2027-02-28", "2027-03-30"}},
		{Schedule{Unit: models.RecurrenceMonth, Count: 1, Day: 31}, "2027-03-31", []string{"2027-04-30", "2027-05-31"}},
		{Schedule{Unit: models.RecurrenceMonth, Count: 1, Day: 31}, "2027-03-15", []string{"2027-04-15", "2027-05-15"}},
		{Schedule{Unit: models.RecurrenceMonth, Count: 1, LastDayInMonth: true}, "2027-01-31", []string{"2027-02-28", "2027-03-31"}},
		{Schedule{Unit: models.RecurrenceMonth, Count: 3}, "2026-12-03", []string{"2027-03-03", "2027-06-03"}},
		{Schedule{Unit: models.RecurrenceDay, Count: 14}, "2026-12-25", []string{"2027-01-08", "2027-01-22"}},
		{Schedule{Unit: models.RecurrenceMonth, Count: 0}, "2026-12-03", []string{"2027-01-03", "2027-02-03"}},
	} {
		first := tc.schedule.Next(day(tc.from))
		if got := days(first, tc.schedule.Next(first)); !slices.Equal(got, tc.want) {
			t.Errorf("%+v from %s: got %v, want %v", tc.schedule, tc.from, got, tc.want)
		}
	}
}

func TestTheFirstOccurrenceAndTheEndsOfMonths(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ got, want string }{
		{First(day("2026-12-03"), false).String(), "2026-12-03"},
		{First(day("2026-12-03"), true).String(), "2026-12-31"},
		{First(day("2028-02-10"), true).String(), "2028-02-29"},
		{EndOfPreviousMonth(day("2026-03-10")).String(), "2026-02-28"},
		{EndOfPreviousMonth(day("2027-01-01")).String(), "2026-12-31"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %s, want %s", tc.got, tc.want)
		}
	}
}

func TestDateVariables(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ text, on, want string }{
		{"#d-1#.#m+1#.#y+1#", "2026-03-10", "9.4.2027"},
		{"Nájem #m#/#y#", "2026-12-01", "Nájem 12/2026"},
		{"#m+1#", "2026-12-15", "1"},
		{"#m-1#", "2026-01-15", "12"},
		{"#x# and #d", "2026-05-07", "#x# and #d"},
		{"#m+1#/#y#", "2026-12-15", "1/2026"},
		{"#d-1#", "2026-03-01", "28"},
		{"Služby #m#/#y#", "2026-07-01", "Služby 7/2026"},
	} {
		if got := FillDateVariables(tc.text, day(tc.on)); got != tc.want {
			t.Errorf("%q on %s: got %q, want %q", tc.text, tc.on, got, tc.want)
		}
	}
}

func TestLineVariablesFillOnlyTheNames(t *testing.T) {
	t.Parallel()
	lines := []models.DocumentLine{{Name: "Hosting #m#/#y#", UnitName: "#m#", Quantity: numeric.FromInt(1)}}

	filled := FillLineVariables(lines, day("2026-12-03"))
	if filled[0].Name != "Hosting 12/2026" || filled[0].UnitName != "#m#" || lines[0].Name != "Hosting #m#/#y#" {
		t.Errorf("got %+v, source %+v", filled[0], lines[0])
	}
	if FillOptional(nil, day("2026-12-03")) != nil {
		t.Error("an empty text stays empty")
	}
}
