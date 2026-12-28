package accounting

import (
	"maps"
	"slices"
)

type Year struct {
	Lines map[Field]int
}

var Years = map[int]Year{
	2025: {Lines: map[Field]int{Small: 12, Taxable: 15, Exempt: 16, OutputVAT: 17, Phone: 43, Advice: 46, IT: 50, Supplies: 51, Advertising: 54, InputVAT: 57, Other: 60}},
	2026: {Lines: map[Field]int{Small: 12, Taxable: 15, Exempt: 16, OutputVAT: 17, Phone: 44, Advice: 47, IT: 51, Supplies: 52, Advertising: 55, InputVAT: 58, Other: 61}},
	2027: {},
}

func Supported(year int) bool {
	_, ok := Years[year]
	return ok
}

func Through(year int) []int {
	var out []int
	for _, y := range slices.Backward(slices.Sorted(maps.Keys(Years))) {
		if y <= year {
			out = append(out, y)
		}
	}
	return out
}

func latestForm(before int) int {
	latest := 0
	for year, y := range Years {
		if year < before && y.Lines != nil {
			latest = max(latest, year)
		}
	}
	return latest
}
