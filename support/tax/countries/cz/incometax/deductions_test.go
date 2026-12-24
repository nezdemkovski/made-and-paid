package incometax

import (
	"testing"

	"app/support/tax/decimal"
)

func newLoan(amount string, months int) Mortgage {
	return Mortgage{Amount: m(amount), Months: months, AcquiredAfter2021: true}
}

func oldLoan(amount string, months int) Mortgage {
	return Mortgage{Amount: m(amount), Months: months}
}

func TestTaxBase(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		profit string
		dd     Deductions
		want   string
	}{
		{name: "gifts and capped savings deducted", profit: "500000",
			dd:   Deductions{Gifts: []decimal.Money{m("5000")}, Pension: []decimal.Money{m("30000")}, LifeInsurance: []decimal.Money{m("30000")}},
			want: "447000"},
		{name: "rounded down to hundreds", profit: "100050", want: "100000"},
		{name: "gifts below the minimum are not deductible", profit: "100000", dd: Deductions{Gifts: []decimal.Money{m("500")}}, want: "100000"},
		{name: "mortgage interest for part of the year", profit: "500000",
			dd: Deductions{Mortgages: []Mortgage{{Amount: m("100000"), Months: 6, AcquiredAfter2021: true}}}, want: "425000"},
		{name: "new loans share one household limit", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{newLoan("150000", 12), newLoan("150000", 12)}}, want: "850000"},
		{name: "new loans paid in the same months share the prorated limit", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{newLoan("60000", 6), newLoan("60000", 6)}}, want: "925000"},
		{name: "old loans fill the overall limit left by new loans", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{oldLoan("300000", 12), newLoan("150000", 12)}}, want: "700000"},
		{name: "small old loan adds to a full new limit", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{oldLoan("50000", 12), newLoan("150000", 12)}}, want: "800000"},
		{name: "old loans above the overall limit", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{oldLoan("450000", 12), newLoan("50000", 12)}}, want: "700000"},
		{name: "both kinds above their limits", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{oldLoan("450000", 12), newLoan("200000", 12)}}, want: "700000"},
		{name: "old loan for part of the year", profit: "1000000",
			dd: Deductions{Mortgages: []Mortgage{oldLoan("200000", 6)}}, want: "850000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := taxBase(d(tc.profit), tc.dd, 2026); got.String() != tc.want {
				t.Fatal(got)
			}
		})
	}
}

func TestDonationThresholds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ profit, gift, base string }{
		{"100000", "999.99", "100000"},
		{"100000", "1000", "99000"},
		{"40000", "799.99", "40000"},
		{"40000", "800", "40000"},
		{"40000", "801", "39100"},
		{"40000", "800.01", "39100"},
	} {
		got := taxBase(d(tc.profit), Deductions{Gifts: []decimal.Money{m(tc.gift)}}, 2026)
		if got.String() != tc.base {
			t.Errorf("profit %s, gift %s: base %s, want %s", tc.profit, tc.gift, got, tc.base)
		}
	}
}
