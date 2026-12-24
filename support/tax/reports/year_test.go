package reports

import "testing"

func TestYearRowsCompareWithTheYearBefore(t *testing.T) {
	t.Parallel()
	out := Year(YearOptions{Year: 2026, Period: Months, Ledger: Ledger{
		Income: []Entry{ent("2026-03-02", "1000.10"), ent("2026-03-20", "0.20"), ent("2025-03-01", "800")},
		Costs:  []Entry{ent("2026-03-05", "400.05")},
	}})
	r := out.Rows[2]
	if r.Key != "2026-03" || s(r.Income, r.Expenses, r.Result, r.PrevIncome) != "1000.30 400.05 600.25 800.00" || s(*r.IncomeYoy) != "25.04" {
		t.Fatalf("row %+v", r)
	}
	if out.Rows[0].IncomeYoy != nil || s(out.Totals.Income) != "1000.30" {
		t.Fatalf("totals %+v", out.Totals)
	}
}

func TestATableOfYearsHasNoYearBeforeInItsTotals(t *testing.T) {
	t.Parallel()
	out := Year(YearOptions{Year: 2026, Period: Years, Ledger: Ledger{
		Income: []Entry{ent("2026-03-02", "1000.10"), ent("2025-03-01", "800")},
		Costs:  []Entry{ent("2026-03-05", "400.05"), ent("2025-03-01", "1")},
	}})
	if got := s(out.Headline.Expenses, out.Headline.Result); got != "400.05 600.05" {
		t.Fatalf("selected year expenses and result %s", got)
	}
	if len(out.Rows) != 12 || out.Rows[11].IncomeYoy == nil || s(*out.Rows[11].IncomeYoy) != "25.01" {
		t.Fatalf("rows %+v", out.Rows)
	}
	if s(out.Totals.Income, out.Totals.PrevIncome) != "1800.10 0.00" || out.Totals.IncomeYoy != nil {
		t.Fatalf("totals %+v", out.Totals)
	}
}

func TestYearReportComparesTheFirstDisplayedPeriodWithPriorReceipts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		period                            Period
		previousDate, firstDate, lastDate string
		firstKey, lastKey, headline       string
	}{
		{Months, "2025-01-31", "2026-01-01", "2026-12-31", "2026-01", "2026-12", "150.00"},
		{Quarters, "2023-03-31", "2024-02-29", "2026-10-01", "2024-Q1", "2026-Q4", "100.00"},
		{Years, "2014-12-31", "2015-01-01", "2026-08-15", "2015", "2026", "100.00"},
	} {
		t.Run(string(tc.period), func(t *testing.T) {
			t.Parallel()
			out := Year(YearOptions{Year: 2026, Period: tc.period, Ledger: Ledger{Income: []Entry{
				ent(tc.previousDate, "40"), ent(tc.firstDate, "50"), ent(tc.lastDate, "100"),
			}}})
			if s(out.Headline.Income) != tc.headline {
				t.Fatalf("headline %v", out.Headline)
			}
			first, last := out.Rows[0], out.Rows[len(out.Rows)-1]
			if first.Key != tc.firstKey || last.Key != tc.lastKey || s(first.PrevIncome, first.Income, last.Income, out.Totals.Income) != "40.00 50.00 100.00 150.00" {
				t.Fatalf("first %+v, last %+v, total %s", first, last, out.Totals.Income)
			}
		})
	}
}
