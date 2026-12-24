package ecb

import (
	"go.laravel.com/date"
	"testing"
)

func TestECBRejectsInvalidOrAmbiguousUnits(t *testing.T) {
	day, _ := date.Parse("2026-12-11")
	const usd = `<Cube currency="USD" rate="1.082"/>`
	for _, body := range []string{"", usd + usd, `<Cube currency="USD" rate="-1.0"/>`, `<Cube currency="USD" rate="0"/>`, `<Cube currency="USD" rate="x"/>`, `<Cube currency="GBP" rate="1.3"/>`, `<Cube`} {
		if _, err := read([]byte(`<Cube xmlns="http://www.ecb.int/vocabulary/2002-08-01/eurofxref" time="2026-12-11">`+body+`</Cube>`), "USD", day); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestECBUsesTargetClosingDaysRatherThanLocalHolidays(t *testing.T) {
	for day, want := range map[string]bool{"2026-04-03": true, "2026-04-06": true, "2026-12-25": true, "2026-12-24": false, "2026-01-01": true, "2026-05-01": true, "2026-12-11": false, "2026-12-13": true} {
		d, _ := date.Parse(day)
		if closed(d) != want {
			t.Errorf("closing date %s", day)
		}
	}
}
