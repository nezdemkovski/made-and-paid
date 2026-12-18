package reports

import (
	"maps"
	"slices"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type RecurringPlan struct {
	Net    []num.Amount
	Gross  []num.Amount
	Counts map[string]int
}

type RecurringTotal struct {
	Key   string
	Count int
	Net   num.Amount
	Gross num.Amount
}

func RecurringTotals(plans []RecurringPlan, scale uint32) []RecurringTotal {
	byPeriod := make(map[string]RecurringTotal)
	for _, p := range plans {
		net, gross := sum(p.Net), sum(p.Gross)
		for key, n := range p.Counts {
			total, ok := byPeriod[key]
			if !ok {
				total = RecurringTotal{Key: key, Net: decimal.Zero(), Gross: decimal.Zero()}
			}
			total.Count += n
			total.Net = decimal.Add(total.Net, decimal.Mul(net, decimal.Int(n)))
			total.Gross = decimal.Add(total.Gross, decimal.Mul(gross, decimal.Int(n)))
			byPeriod[key] = total
		}
	}
	totals := make([]RecurringTotal, 0, len(byPeriod))
	for _, key := range slices.Sorted(maps.Keys(byPeriod)) {
		total := byPeriod[key]
		total.Net = total.Net.Rescale(scale)
		total.Gross = total.Gross.Rescale(scale)
		totals = append(totals, total)
	}
	return totals
}

func sum(amounts []num.Amount) num.Amount {
	total := num.MakeAmount(0, 0)
	for _, a := range amounts {
		total = decimal.Add(total, a)
	}
	return total
}
