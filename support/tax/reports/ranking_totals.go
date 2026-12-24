package reports

import (
	"sort"

	"app/support/tax/decimal"
)

type RankRow struct {
	SubjectID *int
	Name      string
	Amount    decimal.Money
	Count     int
}

type rankKey struct {
	id   int
	name string
}

type Ranking struct {
	index map[rankKey]int
	rows  []RankRow
}

func (ranking *Ranking) Add(r Entry) {
	key := rankKey{name: r.Name}
	if r.SubjectID != nil && *r.SubjectID != 0 {
		key = rankKey{id: *r.SubjectID}
	}
	if ranking.index == nil {
		ranking.index = make(map[rankKey]int)
	}
	i, ok := ranking.index[key]
	if !ok {
		i = len(ranking.rows)
		ranking.index[key] = i
		ranking.rows = append(ranking.rows, RankRow{SubjectID: r.SubjectID, Name: r.Name, Amount: decimal.ZeroMoney()})
	}
	g := &ranking.rows[i]
	g.Amount = g.Amount.Plus(r.Amount)
	g.Count++
}

func (ranking Ranking) Rows(limit int) []RankRow {
	rows := make([]RankRow, 0, len(ranking.rows))
	for _, g := range ranking.rows {
		g.Amount = g.Amount.Round()
		if g.Amount.IsPositive() {
			rows = append(rows, g)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Amount.Compare(rows[j].Amount.Amount) > 0 })
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	return rows
}
