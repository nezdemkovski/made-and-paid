package de

import "testing"

func TestBankDirectoryNeedsItsOfficialValidityHeader(t *testing.T) {
	for _, raw := range []string{
		"10000000\tMARKDEF1100\tBundesbank\n",
		"#\t2027-03-08\t2027-03-07\thttps://www.bundesbank.de/blz.csv\n",
		"#\t2026-12-07\t2027-03-07\thttps://example.org/blz.csv\n",
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("loaded %q", raw)
				}
			}()
			mustLoadBankDirectory(raw)
		}()
	}
}
