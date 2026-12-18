package cnb

import (
	"testing"

	"go.laravel.com/date"
)

func TestUnlistedCurrencyRequiresAValidDailyTable(t *testing.T) {
	t.Parallel()
	day, err := date.Parse("2026-12-15")
	if err != nil {
		t.Fatal(err)
	}
	const header = "14 Dec 2026 #239\nCountry|Currency|Amount|Code|Rate\n"
	const quotes = "EMU|euro|1|EUR|24.51\nUSA|dollar|1|USD|21.25\n"
	for _, tc := range []struct {
		name  string
		body  string
		valid bool
	}{
		{"published", header + quotes, true},
		{"empty", header, false},
		{"no header", "14 Dec 2026 #239\n" + quotes, false},
		{"truncated", header + quotes + "UAE|dirham|1|AED", false},
		{"invalid quote", header + quotes + "UAE|dirham|1|AED|0", false},
		{"stale", "01 Dec 2026 #230\nCountry|Currency|Amount|Code|Rate\n" + quotes, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			table, ok := readRate(tc.body, "AED", day)
			if ok != tc.valid || table.Rate != nil {
				t.Fatalf("table %+v, valid %t", table, ok)
			}
		})
	}
}
