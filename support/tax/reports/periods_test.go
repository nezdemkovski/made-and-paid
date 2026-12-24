package reports

import "testing"

func TestAnnualEntriesWithoutAMonthNeverEnterAQuarter(t *testing.T) {
	t.Parallel()
	ledger := Ledger{Income: []Entry{ent("2026", "200"), ent("2026-03-31", "30"), ent("2026-04-01", "40")}}
	annual := Year(YearOptions{Year: 2026, Period: Years, Ledger: ledger})
	if got := s(annual.Totals.Income); got != "270.00" {
		t.Fatalf("annual total %s", got)
	}
	ledger.Income = append(ledger.Income, ent("2026-xx-01", "500"))
	quarterly := Year(YearOptions{Year: 2026, Period: Quarters, Ledger: ledger})
	if got := s(quarterly.Rows[8].Income, quarterly.Rows[9].Income, quarterly.Totals.Income); got != "30.00 40.00 70.00" {
		t.Fatalf("Q1, Q2 and total with missing and malformed months: %s", got)
	}
}
