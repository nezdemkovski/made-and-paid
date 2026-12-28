package vat

var supplementYears = map[int]struct{}{
	2026: {},
	2027: {},
}

func SupplementYear(year int) bool {
	_, ok := supplementYears[year]
	return ok
}
