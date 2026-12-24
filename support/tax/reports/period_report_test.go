package reports

import "testing"

func TestPeriodReport(t *testing.T) {
	t.Parallel()
	three := 3
	out := PeriodReport(PeriodOptions{Year: 2026, Period: Quarters, No: 1, Ledger: Ledger{
		Income: []Entry{{Date: "2026-03-02", Amount: m("1000.10"), TagID: &three}, ent("2023-03-01", "800")},
		Costs:  []Entry{ent("2026-02-01", "5")},
	}})
	if out.Key != "2026-Q1" || out.From != "2026-01-01" || out.To != "2026-03-31" || s(out.Totals.Result) != "995.10" {
		t.Fatalf("period %+v", out)
	}
	if len(out.History) != 5 || out.History[0].Year != 2022 || out.History[1].Key != "2023-Q1" || s(out.History[1].Income) != "800.00" {
		t.Fatalf("history %+v", out.History)
	}
	if len(out.Tags) != 2 || out.Tags[0].TagID != nil || s(out.Tags[1].Income) != "1000.10" {
		t.Fatalf("tags %+v", out.Tags)
	}
	if y := PeriodReport(PeriodOptions{Year: 2026, Period: Years, No: 7}); y.No != 1 || y.Key != "2026" {
		t.Fatalf("year %+v", y)
	}
}
