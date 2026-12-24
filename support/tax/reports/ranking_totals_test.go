package reports

import (
	"fmt"
	"testing"
)

func rankEntries(limit int, entries []Entry) []RankRow {
	var ranking Ranking
	for _, r := range entries {
		ranking.Add(r)
	}
	return ranking.Rows(limit)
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
