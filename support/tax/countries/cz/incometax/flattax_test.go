package incometax

import (
	"testing"

	"app/support/tax/country"
)

func TestEETOffOnlyChangesFirstBandIncomeTaxIn2027(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year int
		band FlatTaxBand
		off  bool
		want string
	}{
		{2026, FirstBand, true, "100.00"},
		{2027, FirstBand, false, "100.00"},
		{2027, FirstBand, true, "1500.00"},
		{2027, SecondBand, true, "4963.00"},
		{2027, ThirdBand, true, "9320.00"},
	} {
		in := baseEstimate()
		in.Year, in.AccountingType, in.Months, in.FlatTaxBand, in.EETOff = tc.year, FlatTax, 1, tc.band, tc.off
		if got := s(rowOf(t, estimate(t, in), country.LevyIncomeTax).Due); got != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
}

func TestFlatTaxBand(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		band FlatTaxBand
		dues string
	}{
		{name: "first band", band: FirstBand, dues: "17268.00 9918.00 300.00"},
		{name: "the first band when none is named", dues: "17268.00 9918.00 300.00"},
		{name: "second band", band: SecondBand, dues: "24573.00 10773.00 14889.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			in := baseEstimate()
			in.AccountingType, in.FlatTaxBand, in.Months = FlatTax, tc.band, 3
			e := estimate(t, in)
			if got := s(rowOf(t, e, country.LevySocial).Due, rowOf(t, e, country.LevyHealth).Due, rowOf(t, e, country.LevyIncomeTax).Due); got != tc.dues {
				t.Fatal(got)
			}
		})
	}
}
