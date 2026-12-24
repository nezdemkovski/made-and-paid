package reports

import (
	"fmt"
	"testing"

	"app/support/tax/decimal"
)

func TestTagYearListsItsDocumentsNewestFirst(t *testing.T) {
	t.Parallel()
	three := 3
	out := Tag(TagOptions{Year: 2026, TagID: &three, Ledger: Ledger{
		Income: []Entry{
			{Kind: "invoice", ID: 5, Date: "2026-03-02", Amount: m("1000.10"), TagID: &three},
			{Kind: "invoice", ID: 5, Date: "2026-04-02", Amount: m("1"), TagID: &three},
			{Kind: "invoice", ID: 6, Date: "2026-03-02", Amount: m("7")},
		},
		Costs: []Entry{{Kind: "expense", ID: 9, Date: "2026-02-01", Amount: m("5"), TagID: &three}},
	}})
	if s(out.Months[2].Income, out.Months[1].Profit, out.Totals.Result) != "1000.10 -5.00 996.10" {
		t.Fatalf("months %+v totals %+v", out.Months, out.Totals)
	}
	if fmt.Sprintf("%d %s %s", len(out.Documents), out.Documents[0].Date, s(out.Documents[0].AmountLocal)) != "2 2026-04-02 1001.10" {
		t.Fatalf("documents %+v", out.Documents)
	}
	if len(out.Tags) != 2 {
		t.Fatalf("tags %+v", out.Tags)
	}
}

func TestTagKeepsInvoiceAndExpenseWithSameIDAndPaymentDateSeparate(t *testing.T) {
	t.Parallel()
	out := Tag(TagOptions{Year: 2026, Ledger: Ledger{
		Income: []Entry{
			{Kind: "invoice", ID: 7, Date: "2026-03-02", Amount: m("40.05")},
			{Kind: "invoice", ID: 7, Date: "2026-03-02", Amount: m("59.95")},
		},
		Costs: []Entry{{Kind: "expense", ID: 7, Date: "2026-03-02", Amount: m("25")}},
	}})
	if len(out.Documents) != 2 || out.Documents[0].Kind != "invoice" || out.Documents[1].Kind != "expense" {
		t.Fatalf("documents in ledger order: %+v", out.Documents)
	}
	if got := s(out.Documents[0].AmountLocal, out.Documents[1].AmountLocal, out.Totals.Result); got != "100.00 25.00 75.00" {
		t.Fatalf("invoice, expense and profit: %s", got)
	}
}

func TestTagChartBucketsFollowThePeriodTotalsStayInTheYear(t *testing.T) {
	t.Parallel()
	three := 3
	ledger := Ledger{Income: []Entry{
		{Kind: "invoice", ID: 1, Date: "2024-05-02", Amount: m("100"), TagID: &three},
		{Kind: "invoice", ID: 2, Date: "2026-11-02", Amount: m("40.50"), TagID: &three},
	}}
	for _, tc := range []struct {
		name   string
		period Period
		want   string
	}{
		{"quarters", Quarters, "12 2024-Q1 100.00 40.50 40.50"},
		{"years", Years, "12 2015 100.00 40.50 40.50"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out := Tag(TagOptions{Year: 2026, Period: tc.period, TagID: &three, Ledger: ledger})
			var first, last decimal.Money
			for _, r := range out.Months {
				if r.Income.Compare(decimal.ZeroMoney().Amount) > 0 && first.IsZero() {
					first = r.Income
				}
			}
			last = out.Months[len(out.Months)-1].Income
			got := fmt.Sprintf("%d %s %s %s %s", len(out.Months), out.Months[0].Key, s(first), s(last), s(out.Totals.Income))
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
