package cnb

import (
	"strings"
	"testing"

	"go.laravel.com/date"
)

func TestPublishedUnitCountsAndDateBoundsApplyTogether(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		requested string
		accepted  bool
	}{
		{"2026-12-10", false}, {"2026-12-11", true}, {"2026-12-13", true}, {"2026-12-18", false}, {"2026-12-19", false},
	} {
		day, err := date.Parse(tc.requested)
		if err != nil {
			t.Fatal(err)
		}
		for _, quote := range []struct{ line, want string }{
			{"1|EUR|25.25", "25.250000"}, {"100|JPY|15.50", "0.155000"}, {"1000|KRW|17,325", "0.017325"},
		} {
			body := "11 Dec 2026 #239\nCountry|Currency|Amount|Code|Rate\nMarket|currency|" + quote.line + "\n"
			table, ok := readRate(body, strings.Split(quote.line, "|")[1], day)
			if ok != tc.accepted || (ok && (table.Rate == nil || table.Rate.String() != quote.want)) || (!ok && table.Rate != nil) {
				t.Errorf("%s on %s: rate %v, accepted %t", quote.line, tc.requested, table.Rate, ok)
			}
		}
	}
}
