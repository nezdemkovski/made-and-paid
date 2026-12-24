package vat

import "testing"

func TestDeductionRoundsOnceAfterCombiningRowsWithinEachBand(t *testing.T) {
	t.Parallel()
	d := Document{
		Kind: Received, Date: "2026-03-04", PartyCountry: "CZ", PartyVatNo: "CZ12345678", DeductionPercent: new(50),
		Rows: []Row{
			row(21, "100.01", "21.00"), row(21, "100.01", "21.00"),
			row(12, "-100.01", "-12.00"), row(12, "-100.01", "-12.00"),
		},
	}
	b := deductibleBands(bandsOf(d), d)
	if got := s(b.B1.Base, b.B1.VAT, b.B2.Base, b.B2.VAT); got != "100.01 21.00 -100.01 -12.00" {
		t.Errorf("50%% deductible bases and tax by band: %s", got)
	}
}
