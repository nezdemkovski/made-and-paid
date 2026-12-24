package cnb

import (
	"testing"

	"go.laravel.com/date"
)

func TestUnlistedCurrencyRequiresAValidDailyTable(t *testing.T) {
	t.Parallel()
	day, err := date.Parse("2026-12-14")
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

func TestDailyFixingExpiresOnTheNextCzechWorkingDay(t *testing.T) {
	for _, tc := range []struct {
		header, request string
		ok              bool
	}{
		{"04 Dec 2026", "2026-12-06", true}, {"04 Dec 2026", "2026-12-07", false},
		{"02 Apr 2026", "2026-04-06", true}, {"02 Apr 2026", "2026-04-07", false},
		{"23 Dec 2026", "2026-12-27", true}, {"23 Dec 2026", "2026-12-28", false},
		{"31 Dec 2026", "2027-01-03", true}, {"31 Dec 2026", "2027-01-04", false},
	} {
		d, err := date.Parse(tc.request)
		if err != nil {
			t.Fatal(err)
		}
		table, ok := readRate(tc.header+" #233\nCountry|Currency|Amount|Code|Rate\nIndonesia|rupiah|1000|IDR|1.227\n", "IDR", d)
		if ok != tc.ok || ok && table.Rate.String() != "0.001227" {
			t.Errorf("%s on %s: %+v valid=%t", tc.header, tc.request, table, ok)
		}
	}
}
