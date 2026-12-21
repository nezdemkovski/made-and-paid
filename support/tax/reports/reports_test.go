package reports

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

func m(s string) decimal.Money { return decimal.NewMoney(decimal.MustParse(s)) }

func ent(date, amount string) Entry { return Entry{Date: date, Amount: m(amount)} }

func s(ms ...decimal.Money) string {
	out := make([]string, len(ms))
	for i, x := range ms {
		out[i] = x.Rescale(2).String()
	}
	return strings.Join(out, " ")
}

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
	}})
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
		firstKey, lastKey                 string
	}{
		{Months, "2025-01-31", "2026-01-01", "2026-12-31", "2026-01", "2026-12"},
		{Quarters, "2023-03-31", "2024-02-29", "2026-10-01", "2024-Q1", "2026-Q4"},
		{Years, "2014-12-31", "2015-01-01", "2026-08-15", "2015", "2026"},
	} {
		t.Run(string(tc.period), func(t *testing.T) {
			t.Parallel()
			out := Year(YearOptions{Year: 2026, Period: tc.period, Ledger: Ledger{Income: []Entry{
				ent(tc.previousDate, "40"), ent(tc.firstDate, "50"), ent(tc.lastDate, "100"),
			}}})
			first, last := out.Rows[0], out.Rows[len(out.Rows)-1]
			if first.Key != tc.firstKey || last.Key != tc.lastKey || s(first.PrevIncome, first.Income, last.Income, out.Totals.Income) != "40.00 50.00 100.00 150.00" {
				t.Fatalf("first %+v, last %+v, total %s", first, last, out.Totals.Income)
			}
		})
	}
}

func TestTagSumsPutUntaggedFirstThenTheBiggest(t *testing.T) {
	t.Parallel()
	one, two := 1, 2
	got := tagSums(Ledger{
		Income: []Entry{{Date: "2026-01-01", Amount: m("10"), TagID: &one}, {Date: "2026-01-01", Amount: m("50"), TagID: &two}},
		Costs:  []Entry{{Date: "2026-01-01", Amount: m("5")}},
	})
	if got[0].TagID != nil || *got[1].TagID != 2 || *got[2].TagID != 1 {
		t.Fatalf("order %+v", got)
	}
}

func TestTagSharesUseOnlyPositiveBalancesAndRoundOnceToTenths(t *testing.T) {
	t.Parallel()
	one, two := 1, 2
	got := tagSums(Ledger{
		Income: []Entry{{Amount: m("12.45")}, {Amount: m("87.55"), TagID: &one}, {Amount: m("-1"), TagID: &two}},
		Costs:  []Entry{{Amount: m("1000")}, {Amount: m("-875.51")}, {Amount: m("875.51"), TagID: &two}},
	})
	for i, want := range []string{"12.50 12.40", "0.00 87.60", "87.60 0.00"} {
		if shares := s(got[i].IncomeShare, got[i].ExpenseShare); shares != want {
			t.Errorf("tag %d shares %s, want %s", i, shares, want)
		}
	}
	negative := tagSums(Ledger{Income: []Entry{{Amount: m("-10")}}})
	if shares := s(negative[0].IncomeShare, negative[0].ExpenseShare); shares != "0.00 0.00" {
		t.Errorf("no positive balances: %s", shares)
	}
}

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

func rankEntries(limit int, entries []Entry) []RankRow {
	var ranking Ranking
	for _, r := range entries {
		ranking.Add(r)
	}
	return ranking.Rows(limit)
}

func TestMonthlyPaymentsCombineSignedAmountsWithoutRounding(t *testing.T) {
	t.Parallel()
	var entries []Entry
	for _, e := range []Entry{ent("2025-12-01", "30"), ent("2026-01-01", "10.005"), ent("2026-01-01", "-1.001")} {
		entries = AppendByDateOwned(entries, e)
	}
	if len(entries) != 2 || entries[0].Date != "2025-12-01" || entries[1].Date != "2026-01-01" || s(entries[0].Amount, entries[1].Amount) != "30.00 9.00" {
		t.Fatal(entries)
	}
}

func TestRanksContactsWithAPositiveSum(t *testing.T) {
	t.Parallel()
	a, b := 1, 2
	rows := rankEntries(0, []Entry{{SubjectID: &a, Name: "A", Amount: m("10")}, {SubjectID: &b, Name: "B", Amount: m("30")},
		{SubjectID: &a, Name: "A", Amount: m("25.5")}, {Name: "Nula", Amount: m("0")}})
	if fmt.Sprintf("%d %s %s %d", len(rows), rows[0].Name, s(rows[0].Amount), rows[0].Count) != "2 A 35.50 2" {
		t.Fatalf("rows %+v", rows)
	}
	if limited := rankEntries(1, []Entry{{Name: "A", Amount: m("1")}, {Name: "B", Amount: m("2")}}); len(limited) != 1 || limited[0].Name != "B" {
		t.Fatalf("limited %+v", limited)
	}
}

func TestGoals(t *testing.T) {
	t.Parallel()
	out := GoalsOf([]GoalMonth{{Incomes: m("1000"), Expenses: m("300"), ActualIncome: m("750"), ActualExpenses: m("400")}})
	inv, exp := out.Invoices.Months[0], out.Expenses.Months[0]
	if s(inv.Difference, *inv.Fulfilment) != "-250.00 75.00" || !inv.Behind || !exp.Behind || s(out.Profits.Total.Plan) != "700.00" {
		t.Fatalf("goals %+v %+v", inv, exp)
	}
	if empty := GoalsOf([]GoalMonth{{}}); empty.Invoices.Months[0].Fulfilment != nil {
		t.Fatalf("no plan %+v", empty.Invoices.Months[0])
	}
}

func TestMonthlyPrefillAdjustsLastYearsActuals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		pct  *num.Percentage
		want string
	}{
		{name: "plus 10 %, whole units", pct: ptr(num.MakePercentage(10, 2)), want: "1100.00"},
		{name: "never negative", pct: ptr(num.MakePercentage(-150, 2)), want: "0.00"},
		{name: "as it was without a percentage", want: "1000.40"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out := Monthly(MonthlyOptions{Year: 2025, IncomePct: tc.pct, Ledger: Ledger{Income: []Entry{ent("2025-01-10", "1000.40")}}})
			if s(out.Months[0].Income) != tc.want || s(out.Total.Income) != "1000.40" {
				t.Fatalf("month %v total %v", s(out.Months[0].Income), s(out.Total.Income))
			}
		})
	}
}

func TestMonthlyPrefillRoundsTheAdjustedAmountOnce(t *testing.T) {
	t.Parallel()
	out := Monthly(MonthlyOptions{Year: 2025, IncomePct: ptr(num.MakePercentage(495, 4)), Ledger: Ledger{Income: []Entry{ent("2025-01-10", "10.00")}}})
	if s(out.Months[0].Income) != "10.00" {
		t.Fatalf("10.00 plus 4.95 %% is 10.495, rounded once to %v", s(out.Months[0].Income))
	}
}

func TestTurnoverLeavesOutReverseCharge(t *testing.T) {
	t.Parallel()
	b := Turnover(TurnoverOptions{Limit: m("2000000"), Rows: []TurnoverRow{
		{Amount: m("1500000")}, {Amount: m("700000"), ReverseCharge: true}, {Amount: m("600000"), Abroad: true},
	}})
	if s(b.Amount, b.Total, b.ReverseCharge, b.Abroad, b.Share) != "2100000.00 2800000.00 700000.00 600000.00 100.00" || !b.Exceeded {
		t.Fatalf("turnover %+v", b)
	}
	if none := Turnover(TurnoverOptions{Limit: m("0")}); s(none.Share) != "0.00" || none.Exceeded {
		t.Fatalf("no limit %+v", none)
	}
}

func TestBuckets(t *testing.T) {
	t.Parallel()
	out := Buckets(BucketsOptions{Period: Months, Keys: []string{"2026-01", "2026-02"},
		Ledger: Ledger{Income: []Entry{ent("2026-01-10", "10.5")}, Costs: []Entry{ent("2026-02-10", "3")}},
		Unpaid: []Entry{ent("2026-01-11", "2")}})
	if len(out) != 2 || s(out[0].Income, out[0].Unpaid, out[1].Profit) != "10.50 2.00 -3.00" {
		t.Fatalf("buckets %+v", out)
	}
	if b := Buckets(BucketsOptions{Period: Months}); b == nil || len(b) != 0 {
		t.Fatal("buckets without keys")
	}
}

func TestUnpaid(t *testing.T) {
	t.Parallel()
	out := Unpaid(Receivables{Invoices: []Owed{{Amount: m("10"), Overdue: true}, {Amount: m("5.5")}}})
	if s(out.Invoices.Unpaid, out.Invoices.Overdue) != "15.50 10.00" || out.Invoices.UnpaidCount != 2 || out.Invoices.OverdueCount != 1 || out.Expenses.UnpaidCount != 0 {
		t.Fatalf("unpaid %+v", out)
	}
}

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

func TestSum(t *testing.T) {
	t.Parallel()
	if got := Sum([]decimal.Money{m("1.005"), m("2"), m("3.10")}); s(got) != "6.11" {
		t.Fatal(s(got))
	}
}

func ptr[T any](v T) *T { return &v }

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

func TestLocalPaymentsSettleVATFirst(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ paid, previous, want string }{
		{"250", "0", "0.00 250.00"},
		{"383.60", "250", "0.00 383.60"},
		{"2503", "0", "1869.40 633.60"},
		{"1128.48", "2503", "1128.48 0.00"},
		{"383.61", "250", "0.01 383.60"},
	} {
		t.Run(tc.paid+" after "+tc.previous, func(t *testing.T) {
			t.Parallel()
			split := SplitLocalPayment(LocalPaymentInput{Amount: m(tc.paid), Previous: m(tc.previous), DocumentVAT: m("633.60")})
			if got := s(split.Net, split.VAT); got != tc.want {
				t.Errorf("%s after %s: got %s, want %s", tc.paid, tc.previous, got, tc.want)
			}
		})
	}
}

func TestRefundsReverseTheVATTheyPaid(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		vat      string
		payments []string
		want     []string
		total    string
	}{
		{"pay then refund", "21", []string{"121", "-121"}, []string{"100.00 21.00", "-100.00 -21.00"}, "0.00 0.00"},
		{"overpay then refund the excess", "21", []string{"150", "-29"}, []string{"129.00 21.00", "-29.00 0.00"}, "100.00 21.00"},
		{"partial refund above the VAT", "21", []string{"121", "-50"}, []string{"100.00 21.00", "-50.00 0.00"}, "50.00 21.00"},
		{"partial refund into the VAT", "21", []string{"121", "-110"}, []string{"100.00 21.00", "-100.00 -10.00"}, "0.00 11.00"},
		{"credit note paid then reversed", "-21", []string{"-121", "121"}, []string{"-100.00 -21.00", "100.00 21.00"}, "0.00 0.00"},
		{"refund then pay again", "21", []string{"121", "-121", "121"}, []string{"100.00 21.00", "-100.00 -21.00", "100.00 21.00"}, "100.00 21.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			previous, net, vat := m("0"), m("0"), m("0")
			for i, paid := range tc.payments {
				split := SplitLocalPayment(LocalPaymentInput{Amount: m(paid), Previous: previous, DocumentVAT: m(tc.vat)})
				if got := s(split.Net, split.VAT); got != tc.want[i] {
					t.Errorf("payment %d of %s: got %s, want %s", i+1, paid, got, tc.want[i])
				}
				previous, net, vat = previous.Plus(m(paid)), net.Plus(split.Net), vat.Plus(split.VAT)
			}
			if got := s(net, vat); got != tc.total {
				t.Errorf("totals: got %s, want %s", got, tc.total)
			}
		})
	}
}

func TestLocalPaymentRoundsOnceAndPreservesRefunds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ amount, rate, want string }{
		{"46.07", "24.495", "1128.48"}, {"1", "24.495", "24.50"}, {"-1", "24.495", "-24.50"},
	} {
		if got := s(LocalAmount(Conversion{Amount: m(tc.amount).Amount, Rate: m(tc.rate).Amount})); got != tc.want {
			t.Fatal(got)
		}
	}
	split := SplitLocalPayment(LocalPaymentInput{Amount: m("-2503"), Previous: m("-250"), DocumentVAT: m("-633.60")})
	if got := s(split.Net, split.VAT); got != "-2119.40 -383.60" {
		t.Fatal(got)
	}
}

func TestLocalDealValueUsesStoredPrecision(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ amount, rate, want string }{
		{"33.33", "24.495", "816.42"}, {"33.334", "24.4950001", "816.42"}, {"100000", "24.4950001", "2449500.00"},
	} {
		if got := s(LocalDealAmount(Conversion{Amount: m(tc.amount).Amount, Rate: m(tc.rate).Amount})); got != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
}

func TestReportPercentagesRoundOnceAtHalfACent(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ part, total, want string }{
		{"100.00", "2000000.01", "0.00"},
		{"100.00", "2000000.00", "0.01"},
		{"-100.00", "2000000.00", "-0.01"},
		{"-100.00", "2000000.01", "0.00"},
	} {
		part, total := m(tc.part), m(tc.total)
		goals := GoalsOf([]GoalMonth{{Incomes: total, ActualIncome: part}})
		turnover := Turnover(TurnoverOptions{Limit: total, Rows: []TurnoverRow{{Amount: part}}})
		delta := change{current: total.Plus(part), previous: total}
		for name, got := range map[string]decimal.Money{
			"goal": *goals.Invoices.Total.Fulfilment, "turnover": turnover.Share, "change": *delta.percent(),
		} {
			if s(got) != tc.want {
				t.Errorf("%s %s / %s: got %s, want %s", name, tc.part, tc.total, s(got), tc.want)
			}
		}
	}
}

func TestPartialPaymentsReconcileAcrossPeriods(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ amount, vat, first, last string }{
		{"60.53", "21.01", "39.52 21.01", "60.53 0.00"},
		{"-60.53", "-21.01", "-39.52 -21.01", "-60.53 0.00"},
	} {
		p := LocalPaymentInput{Amount: m(tc.amount), DocumentVAT: m(tc.vat), Previous: m("0")}
		first := SplitLocalPayment(p)
		p.Previous = p.Amount
		last := SplitLocalPayment(p)
		if s(first.Net, first.VAT) != tc.first || s(last.Net, last.VAT) != tc.last {
			t.Fatal(s(first.Net, first.VAT, last.Net, last.VAT))
		}
	}
}

func TestLocalUnitPrice(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ price, rate, want string }{
		{"33.33", "24.495", "816.41835"},
		{"0.00499", "1", "0.00499"},
		{"1.005", "1", "1.00500"},
		{"0.00001", "24.5", "0.00025"},
	} {
		got := LocalUnitPrice(Conversion{Amount: decimal.MustParse(tc.price), Rate: decimal.MustParse(tc.rate)})
		if got.Amount.String() != tc.want {
			t.Errorf("%s at %s: got %s, want %s", tc.price, tc.rate, got.Amount, tc.want)
		}
	}
}

func TestAnnualGoalAcrossLargeMonths(t *testing.T) {
	t.Parallel()
	months := make([]GoalMonth, 10)
	for i := range months {
		months[i] = GoalMonth{Incomes: m("100000000000.00"), ActualIncome: m("950000000000.00")}
	}
	series := GoalsOf(months).Invoices
	if got := series.Total.Fulfilment.String(); got != "950.00" {
		t.Fatalf("plan %s actual %s monthly %s total %s, want 950.00", series.Total.Plan, series.Total.Actual, series.Months[0].Fulfilment, got)
	}
}
