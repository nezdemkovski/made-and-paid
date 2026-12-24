package reports

import "testing"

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

func TestTagShareDoesNotRoundANearTieUpTwice(t *testing.T) {
	got := tagShare(m("124500000000000.00"), m("1000000000000000.01").Amount)
	if got.Amount.String() != "12.4" {
		t.Fatalf("share just below 12.45%% became %s", got.Amount)
	}
}
