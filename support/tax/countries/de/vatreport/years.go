package vatreport

import (
	"maps"
	"slices"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type Limits struct {
	PriorYear, StartYear, Established num.Amount
}

type Rules struct {
	Return        bool
	SmallBusiness Limits
}

var since2025 = Limits{PriorYear: decimal.Int(25000), StartYear: decimal.Int(25000), Established: decimal.Int(100000)}

var years = map[int]Rules{
	2025: {SmallBusiness: since2025},
	2026: {Return: true, SmallBusiness: since2025},
	2027: {Return: true, SmallBusiness: since2025},
}

func TurnoverYear(year int) bool {
	_, ok := years[year]
	return ok
}

func ReturnYears(through int) []int {
	return supported(through, func(r Rules) bool { return r.Return })
}

func LatestTurnoverYear(through int) (int, bool) {
	all := supported(through, func(Rules) bool { return true })
	if len(all) == 0 {
		return 0, false
	}
	return all[0], true
}

func supported(through int, keep func(Rules) bool) []int {
	var out []int
	for _, year := range slices.Backward(slices.Sorted(maps.Keys(years))) {
		if year <= through && keep(years[year]) {
			out = append(out, year)
		}
	}
	return out
}
