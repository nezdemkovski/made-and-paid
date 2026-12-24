package incometax

import (
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestGiftCapChangesTheTaxBaseAfterTheTemporaryExtension(t *testing.T) {
	t.Parallel()
	in := baseEstimate()
	in.AccountingType = SingleEntry
	in.Income = []decimal.Money{m("1000000")}
	in.Deductions.Gifts = []decimal.Money{m("100000"), m("250000")}
	for _, tc := range []struct {
		year int
		want string
	}{
		{2025, "74160.00"}, {2026, "74160.00"}, {2027, "96660.00"},
	} {
		in.Year = tc.year
		got := rowOf(t, estimate(t, in), country.LevyIncomeTax)
		if s(got.Due) != tc.want {
			t.Errorf("%d, gifts 350000: tax after basic credit %s, want %s", tc.year, s(got.Due), tc.want)
		}
	}
}

func TestSingleActivityExpenseCapsAcrossSchedules(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		rate         int
		below, above string
	}{
		{80, "1599999.20 399999.80", "1600000.00 400001.00"},
		{60, "1199999.40 799999.60", "1200000.00 800001.00"},
		{40, "799999.60 1199999.40", "800000.00 1200001.00"},
		{30, "599999.70 1399999.30", "600000.00 1400001.00"},
	} {
		in := baseEstimate()
		in.FlatRate = &tc.rate
		for _, year := range []int{2025, 2026, 2027} {
			in.Year = year
			for _, boundary := range []struct{ receipts, want string }{{"1999999", tc.below}, {"2000001", tc.above}} {
				in.Income = []decimal.Money{m(boundary.receipts)}
				e := estimate(t, in)
				if got := s(e.Expenses, e.Profit); got != boundary.want {
					t.Errorf("%d, %d%% of %s: expenses and profit %s, want %s", year, tc.rate, boundary.receipts, got, boundary.want)
				}
			}
		}
	}
}

func TestFlatTaxAnnualComponentsAndEETOffAreYearSpecific(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		year int
		band FlatTaxBand
		off  bool
		want string
	}{
		{2025, FirstBand, false, "65676.00 37716.00 1200.00"},
		{2026, FirstBand, false, "69072.00 39672.00 1200.00"},
		{2027, FirstBand, false, "72876.00 41856.00 1200.00"},
		{2027, FirstBand, true, "72876.00 41856.00 18000.00"},
		{2027, SecondBand, false, "98292.00 43092.00 59556.00"},
		{2027, ThirdBand, false, "150324.00 63504.00 111840.00"},
	} {
		in := baseEstimate()
		in.Year, in.AccountingType, in.FlatTaxBand, in.EETOff = tc.year, FlatTax, tc.band, tc.off
		e := estimate(t, in)
		if got := s(rowOf(t, e, country.LevySocial).Due, rowOf(t, e, country.LevyHealth).Due, rowOf(t, e, country.LevyIncomeTax).Due); got != tc.want {
			t.Errorf("%d %s, EET off %t: annual social, health and tax %s, want %s", tc.year, tc.band, tc.off, got, tc.want)
		}
	}
}
