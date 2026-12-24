package reports

import "testing"

func TestCashflowByWeek(t *testing.T) {
	t.Parallel()
	out := CashflowOf(CashflowOptions{
		From:     "2026-12-01",
		Weeks:    []Span{{"2026-12-01", "2026-12-07"}, {"2026-12-08", "2026-12-31"}},
		Incoming: []Owed{{Amount: m("100"), Date: "2026-11-30"}, {Amount: m("200.10"), Date: "2026-12-03"}},
		Outgoing: []Owed{{Amount: m("50"), Date: "2026-12-10"}},
	})
	if s(out.Overdue.Income, out.Weeks[0].Income, out.Weeks[1].Net, out.Totals.Net) != "100.00 200.10 -50.00 150.10" {
		t.Fatalf("cashflow %+v", out)
	}
}
