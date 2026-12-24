package reports

import "testing"

func TestUnpaid(t *testing.T) {
	t.Parallel()
	out := Unpaid(Receivables{Invoices: []Owed{{Amount: m("10"), Overdue: true}, {Amount: m("5.5")}}})
	if s(out.Invoices.Unpaid, out.Invoices.Overdue) != "15.50 10.00" || out.Invoices.UnpaidCount != 2 || out.Invoices.OverdueCount != 1 || out.Expenses.UnpaidCount != 0 {
		t.Fatalf("unpaid %+v", out)
	}
}
