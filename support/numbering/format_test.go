package numbering

import (
	"errors"
	"slices"
	"testing"

	"go.laravel.com/date"
)

func day(s string) date.Date {
	d, err := date.Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestRender(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		format string
		seq    int
		want   string
	}{
		{"#yyyy#-#dddd#", 7, "2026-0007"},
		{"1-#yyyy#-#dddd#", 12, "1-2026-0012"},
		{"DDP#yyyy#-#dddd#", 1, "DDP2026-0001"},
		{"N#yyyy##mm##dd#", 3, "N20261203"},
		{"#yy##mm#-#ddd#", 45, "2612-045"},
		{"FA#ddddd#", 123, "FA00123"},
	} {
		got, err := Render(tc.format, day("2026-12-05"), tc.seq)
		if err != nil || got != tc.want {
			t.Errorf("%s/%d: %q %v, want %q", tc.format, tc.seq, got, err, tc.want)
		}
	}
}

func TestInvalidFormats(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		format  string
		problem Problem
	}{
		{"#yyyy-#dddd#", ProblemToken},
		{"#yyyy#-#dddd", ProblemToken},
		{"#zz#-#dddd#", ProblemToken},
		{"fa#dddd#", ProblemLiteral},
		{"FA/#dddd#", ProblemLiteral},
		{"#yyyy#", ProblemSequence},
		{"#dd#-#dd#", ProblemSequence},
		{"#ddddddddddd#", ProblemToken},
	} {
		var fe *FormatError
		if err := Validate(tc.format); !errors.As(err, &fe) || fe.Problem != tc.problem {
			t.Errorf("%s: %v, want %s", tc.format, err, tc.problem)
		}
	}
}

func TestPeriodFollowsTheSmallestDateToken(t *testing.T) {
	t.Parallel()
	for format, want := range map[string]string{
		"#yyyy#-#dddd#":   "2026",
		"#yy#-#dddd#":     "2026",
		"N#yyyy##mm##dd#": "2026-12",
		"FA#dddd#":        "",
	} {
		if got, _ := Period(format, day("2026-12-05")); got != want {
			t.Errorf("%s: %q, want %q", format, got, want)
		}
	}
}

func TestMaxSequenceAndExamples(t *testing.T) {
	t.Parallel()
	if max, _ := MaxSequence("#yyyy#-#dddd#"); max != 9999 {
		t.Fatalf("max %d", max)
	}
	if got := Examples("#yyyy#-#dddd#", day("2026-01-01")); !slices.Equal(got, []string{"2026-0001", "2026-0002", "2026-9999"}) {
		t.Fatalf("examples %v", got)
	}
}

func TestPaymentReferenceKeepsTheLastTenDigits(t *testing.T) {
	t.Parallel()
	for number, want := range map[string]string{"2026-0007": "20260007", "1-2026-0012": "120260012", "ABC12345678901": "2345678901"} {
		if got := PaymentReference(number); got != want {
			t.Errorf("%s: %s, want %s", number, got, want)
		}
	}
}

func TestParseNumber(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		format, number, period string
		seq                    int
		valid                  bool
	}{
		{"N#yyyy##mm##dd#", "N20261221", "2026-12", 21, true},
		{"N#yyyy##mm##dd#", "N20261121", "2026-11", 21, true},
		{"N#yyyy##mm##dd#", "N20261200", "2026-12", 0, true},
		{"N#yyyy##mm##dd#", "N2026129", "", 0, false},
		{"N#yyyy##mm##dd#", "N202612101", "", 0, false},
		{"N#yyyy##mm##dd#", "NAAAA1201", "", 0, false},
		{"N#yyyy##mm##dd#", "D-17", "", 0, false},
		{"D-#dd#", "D-17", "", 17, true},
		{"#ddd#-#yy#", "014-25", "2025", 14, true},
		{"#mm#-#dd#", "11-17", "2026-11", 17, true},
	} {
		period, seq, ok := ParseNumber(tc.format, tc.number, day("2026-12-15"))
		if ok != tc.valid || ok && (period != tc.period || seq != tc.seq) {
			t.Errorf("%s %s: got %q %d %t", tc.format, tc.number, period, seq, ok)
		}
	}
}
