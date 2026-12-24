package reports

import (
	"fmt"
	"testing"
	"time"
)

func edgeLedger(w Span) Ledger {
	from, _ := time.Parse(time.DateOnly, w.From)
	to, _ := time.Parse(time.DateOnly, w.To)
	dates := []string{from.AddDate(0, 0, -1).Format(time.DateOnly), w.From, w.To, to.AddDate(0, 0, 1).Format(time.DateOnly)}
	var l Ledger
	for i, d := range dates {
		e := ent(d, fmt.Sprint(100*(i+1)))
		l.Income, l.Costs = append(l.Income, e), append(l.Costs, e)
	}
	return l
}

func windowed(l Ledger, w Span) Ledger {
	return Ledger{Income: inSpan(l.Income, w), Costs: inSpan(l.Costs, w)}
}

func TestWindowsKeepEveryEntryAReportReads(t *testing.T) {
	t.Parallel()
	for _, p := range []Period{Months, Quarters, Years} {
		t.Run(string(p), func(t *testing.T) {
			t.Parallel()
			w := YearWindow(2026, p)
			l := edgeLedger(w)
			if a, b := fmt.Sprint(Year(YearOptions{Ledger: l, Year: 2026, Period: p})), fmt.Sprint(Year(YearOptions{Ledger: windowed(l, w), Year: 2026, Period: p})); a != b {
				t.Fatalf("year %v: %s != %s", w, a, b)
			}
			w = PeriodWindow(2026, p, 1)
			l = edgeLedger(w)
			if a, b := fmt.Sprint(PeriodReport(PeriodOptions{Ledger: l, Year: 2026, Period: p, No: 1})), fmt.Sprint(PeriodReport(PeriodOptions{Ledger: windowed(l, w), Year: 2026, Period: p, No: 1})); a != b {
				t.Fatalf("period %v: %s != %s", w, a, b)
			}
			w = TagWindow(2026, p)
			l = edgeLedger(w)
			if a, b := fmt.Sprint(Tag(TagOptions{Ledger: l, Year: 2026, Period: p})), fmt.Sprint(Tag(TagOptions{Ledger: windowed(l, w), Year: 2026, Period: p})); a != b {
				t.Fatalf("tag %v: %s != %s", w, a, b)
			}
		})
	}
	w := MonthlyWindow(2026)
	l := edgeLedger(w)
	if a, b := fmt.Sprint(Monthly(MonthlyOptions{Ledger: l, Year: 2026})), fmt.Sprint(Monthly(MonthlyOptions{Ledger: windowed(l, w), Year: 2026})); a != b {
		t.Fatalf("monthly: %s != %s", a, b)
	}
	keys := []string{"2025-Q4", "2026-Q1", "2026-Q2"}
	w = BucketsWindow(keys)
	l = edgeLedger(w)
	if a, b := fmt.Sprint(Buckets(BucketsOptions{Ledger: l, Keys: keys, Period: Quarters})), fmt.Sprint(Buckets(BucketsOptions{Ledger: windowed(l, w), Keys: keys, Period: Quarters})); a != b {
		t.Fatalf("buckets: %s != %s", a, b)
	}
}

func TestWindows(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		got, want Span
	}{
		{"year months", YearWindow(2026, Months), Span{"2025-01-01", "2026-12-31"}},
		{"year quarters", YearWindow(2026, Quarters), Span{"2023-01-01", "2026-12-31"}},
		{"year years", YearWindow(2026, Years), Span{"2014-01-01", "2026-12-31"}},
		{"period month", PeriodWindow(2026, Months, 3), Span{"2022-03-01", "2026-03-31"}},
		{"tag quarters", TagWindow(2026, Quarters), Span{"2024-01-01", "2026-12-31"}},
		{"tag default", TagWindow(2026, ""), Span{"2026-01-01", "2026-12-31"}},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: %+v", tc.name, tc.got)
		}
	}
}
