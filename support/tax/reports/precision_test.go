package reports

import "testing"

func TestSixPlaceExchangeRateRounding(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ amount, rate, want string }{
		{"10.52", "24.490019", "257.63"},
		{"-10.52", "24.490019", "-257.63"},
		{"10.52", "24.490020", "257.64"},
		{"-10.52", "24.490020", "-257.64"},
	} {
		c := Conversion{Amount: m(tc.amount).Amount, Rate: m(tc.rate).Amount}
		if got := s(LocalAmount(c), LocalDealAmount(c)); got != tc.want+" "+tc.want {
			t.Errorf("%s at %s: payment and deal got %s, want %s each", tc.amount, tc.rate, got, tc.want)
		}
	}
}

func TestTagShareNearHalfATenth(t *testing.T) {
	t.Parallel()
	tag := 1
	for _, tc := range []struct{ other, want string }{
		{"1998999.99", "0.10"},
		{"1999000.00", "0.10"},
		{"1999000.01", "0.00"},
	} {
		rows := []Entry{{Amount: m("1000.00")}, {Amount: m(tc.other), TagID: &tag}}
		got := tagSums(Ledger{Income: rows, Costs: rows})[0]
		if shares := s(got.IncomeShare, got.ExpenseShare); shares != tc.want+" "+tc.want {
			t.Errorf("1000 plus %s: income and expense shares got %s, want %s each", tc.other, shares, tc.want)
		}
	}
}

func TestPeriodBoundaryReceipts(t *testing.T) {
	t.Parallel()
	ledger := Ledger{Income: []Entry{
		ent("2023-02-28", "1.00"), ent("2023-03-01", "2.00"),
		ent("2024-02-28", "4.00"), ent("2024-02-29", "8.00"), ent("2024-03-01", "16.00"),
		ent("2024-03-31", "32.00"), ent("2024-04-01", "64.00"),
		ent("2024-12-31", "128.00"), ent("2025-01-01", "256.00"),
	}}
	for _, tc := range []struct {
		period                      Period
		number                      int
		from, to, previous, current string
	}{
		{Months, 2, "2024-02-01", "2024-02-29", "1.00", "12.00"},
		{Quarters, 1, "2024-01-01", "2024-03-31", "3.00", "60.00"},
		{Years, 1, "2024-01-01", "2024-12-31", "3.00", "252.00"},
	} {
		t.Run(string(tc.period), func(t *testing.T) {
			t.Parallel()
			row := PeriodReport(PeriodOptions{Ledger: ledger, Year: 2024, Period: tc.period, No: tc.number})
			if row.From != tc.from || row.To != tc.to {
				t.Errorf("%s: got %s to %s, want %s to %s", row.Key, row.From, row.To, tc.from, tc.to)
			}
			previous := row.History[len(row.History)-2]
			if previous.Income.String() != tc.previous || row.Totals.Income.String() != tc.current {
				t.Errorf("%s: got %s then %s, want %s then %s", row.Key, previous.Income, row.Totals.Income, tc.previous, tc.current)
			}
		})
	}
}
