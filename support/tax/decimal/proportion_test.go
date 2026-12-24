package decimal

import "testing"

func TestCappedPercentagesPreserveBothSidesOfAHalfCent(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ first, second, want string }{
		{"2000000000000", "1000000000000", "0.03"},
		{"1999999999999", "1000000000001", "0.02"},
		{"2000000000001", "999999999999", "0.03"},
		{"0", "0", "0.00"},
	} {
		first, second := MustParse(tc.first), MustParse(tc.second)
		got := CappedPercentages(MustParse("0.05"), Add(first, second), []PercentageShare{
			{Weight: first, Percent: 60, Limit: Int(1200000)},
			{Weight: second, Percent: 30, Limit: Int(600000)},
		})
		if got.Rescale(2).String() != tc.want {
			t.Errorf("%s:%s got %s, want %s", first, second, got, tc.want)
		}
	}
}

func TestCappedPercentagesApplyTheLimitBeforeSumming(t *testing.T) {
	t.Parallel()
	got := CappedPercentages(Int(3000000), Int(4), []PercentageShare{
		{Weight: Int(3), Percent: 80, Limit: Int(1600000)},
		{Weight: Int(1), Percent: 40, Limit: Int(800000)},
	})
	if got.Compare(Int(1900000)) != 0 {
		t.Fatal(got)
	}
}

func TestCappedPercentageDropsTheFractionBeyondTheLimit(t *testing.T) {
	t.Parallel()
	available := MustParse("2000000.01")
	limit := Int(1600000)
	got := CappedPercentages(available, MustParse("2000000.02"), []PercentageShare{
		{Weight: available, Percent: 80, Limit: limit},
	})
	if got.Compare(limit) != 0 {
		t.Fatalf("expected exact cap, got %s", got)
	}
}
