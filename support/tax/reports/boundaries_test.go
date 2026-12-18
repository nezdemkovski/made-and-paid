package reports

import "testing"

func TestReportsAtYearEnd(t *testing.T) {
	t.Parallel()
	ledger := Ledger{
		Income: []Entry{{Kind: EntryInvoice, ID: 7, Date: "2026-12-31", Amount: m("80.75")}},
		Costs:  []Entry{{Kind: EntryExpense, ID: 7, Date: "2026-12-31", Amount: m("15.25")}, {Kind: EntryExpense, ID: 2, Date: "2026-01-01", Amount: m("5")}},
	}
	year := Year(YearOptions{Ledger: ledger, Year: 2026, Period: Months})
	monthly := Monthly(MonthlyOptions{Ledger: ledger, Year: 2026})
	if got := s(year.Totals.Expenses, year.Totals.Result, monthly.Total.Expenses, monthly.Total.Result); got != "20.25 60.50 20.25 60.50" {
		t.Fatal(got)
	}
	if len(monthly.Months) != 12 || s(monthly.Months[11].Income, monthly.Months[11].Expenses) != "80.75 15.25" {
		t.Fatal(monthly.Months)
	}
	docs := Tag(TagOptions{Ledger: ledger, Year: 2026}).Documents
	if len(docs) != 3 || docs[0].Kind != EntryInvoice || docs[1].Kind != EntryExpense || docs[1].ID != 7 {
		t.Fatal(docs)
	}
}

func TestMeetingGoalsExactly(t *testing.T) {
	t.Parallel()
	g := GoalsOf([]GoalMonth{{Incomes: m("240.36"), ActualIncome: m("240.36"), Expenses: m("110.17"), ActualExpenses: m("110.17")}})
	for _, series := range []GoalSeries{g.Invoices, g.Expenses, g.Profits} {
		if series.Total.Behind || series.Months[0].Behind || series.Total.Fulfilment == nil || series.Total.Fulfilment.String() != "100.00" {
			t.Fatal(series)
		}
	}
	if got := s(g.Profits.Total.Actual, g.Profits.Total.Difference); got != "130.19 0.00" {
		t.Fatal(got)
	}
}

func TestRankKeepsDistinctContactsWithTheSameName(t *testing.T) {
	t.Parallel()
	a, b := 1, 2
	rows := rankEntries(2, []Entry{
		{Name: "Supplier", SubjectID: &a, Amount: m("60")},
		{Name: "Supplier", SubjectID: &b, Amount: m("30")},
		{Name: "Renamed", SubjectID: &a, Amount: m("10")},
	})
	if len(rows) != 2 || rows[0].Count != 2 || s(rows[0].Amount, rows[1].Amount) != "70.00 30.00" {
		t.Fatal(rows)
	}
}

func TestCashflowIncludesBothEndsOfTheWeek(t *testing.T) {
	t.Parallel()
	flow := CashflowOf(CashflowOptions{From: "2026-12-07", Weeks: []Span{{From: "2026-12-07", To: "2026-12-13"}},
		Incoming: []Owed{{Date: "2026-12-06", Amount: m("5")}, {Date: "2026-12-07", Amount: m("100")}},
		Outgoing: []Owed{{Date: "2026-12-05", Amount: m("35")}, {Date: "2026-12-13", Amount: m("40")}, {Date: "2026-12-14", Amount: m("10")}}})
	if got := s(flow.Overdue.Net, flow.Weeks[0].Net, flow.Totals.Net); got != "-30.00 60.00 60.00" {
		t.Fatal(got)
	}
}

func TestTagOrderByCombinedActivity(t *testing.T) {
	t.Parallel()
	ledger := Ledger{}
	for id, pair := range [][2]string{{"2", "60"}, {"50", "3"}, {"1", "88"}, {"20", "55"}, {"10", "24"}, {"30", "70"}} {
		ledger.Income = append(ledger.Income, Entry{TagID: &id, Amount: m(pair[0])})
		ledger.Costs = append(ledger.Costs, Entry{TagID: &id, Amount: m(pair[1])})
	}
	rows := tagSums(ledger)
	want := []int{5, 2, 3, 0, 1, 4}
	if len(rows) != len(want) {
		t.Fatal(rows)
	}
	for i, id := range want {
		if rows[i].TagID == nil || *rows[i].TagID != id {
			t.Fatalf("rank %d: want tag %d, got %+v", i+1, id, rows[i])
		}
	}
}

func TestAnnualComparisonFromMonthlyEntries(t *testing.T) {
	t.Parallel()
	ledger := Ledger{Income: []Entry{ent("2025-01", "100"), ent("2025-04", "200")}, Costs: []Entry{ent("2025-03", "35")}}
	for _, period := range []Period{Months, Quarters} {
		table := Year(YearOptions{Year: 2026, Period: period, Ledger: ledger})
		totals := table.Totals
		if got := s(totals.PrevIncome, totals.PrevExpenses, totals.PrevResult); got != "300.00 35.00 265.00" {
			t.Errorf("%s previous totals: %s", period, got)
		}
	}
}

func TestRankKeepsFirstSeenContactWhenAmountsTie(t *testing.T) {
	t.Parallel()
	entries := []Entry{
		{Name: "North", Amount: m("0.01")},
		{Name: "South", Amount: m("50")},
		{Name: "East", Amount: m("100")},
		{Name: "North", Amount: m("49.99")},
	}
	for _, limit := range []int{2, 3} {
		rows := rankEntries(limit, entries)
		if len(rows) != limit || rows[0].Name != "East" || rows[1].Name != "North" || rows[1].Count != 2 || s(rows[1].Amount) != "50.00" {
			t.Errorf("limit %d: %+v", limit, rows)
		}
	}
}
