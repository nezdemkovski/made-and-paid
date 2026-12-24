package vat

import "testing"

func TestOversizedOptionalRowNumbersLeaveTheDocumentInTheExport(t *testing.T) {
	for _, c := range []struct {
		section     string
		last, index int
		want        string
	}{
		{"VetaA1", sixDigitLastRow, 999998, "999999"},
		{"VetaA1", sixDigitLastRow, 999999, ""},
		{"VetaA4", nineDigitLastRow, 999999998, "999999999"},
		{"VetaA4", nineDigitLastRow, 999999999, ""},
		{"VetaA4", nineDigitLastRow, 1000000000, ""},
	} {
		got := el(c.section, attr{"c_radku", epoRowNumber(c.index, c.last)}, attr{"c_evid_dd", "INV"})
		want := "<" + c.section + ` c_evid_dd="INV"/>`
		if c.want != "" {
			want = "<" + c.section + ` c_radku="` + c.want + `" c_evid_dd="INV"/>`
		}
		if got != want {
			t.Errorf("index %d: %s, want %s", c.index, got, want)
		}
	}
}
