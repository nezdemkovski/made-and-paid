package reports

import "testing"

func TestBuckets(t *testing.T) {
	t.Parallel()
	out := Buckets(BucketsOptions{Period: Months, Keys: []string{"2026-01", "2026-02"},
		Ledger: Ledger{Income: []Entry{ent("2026-01-10", "10.5")}, Costs: []Entry{ent("2026-02-10", "3")}},
		Unpaid: []Entry{ent("2026-01-11", "2")}})
	if len(out) != 2 || s(out[0].Income, out[0].Unpaid, out[1].Profit) != "10.50 2.00 -3.00" {
		t.Fatalf("buckets %+v", out)
	}
	if b := Buckets(BucketsOptions{Period: Months}); b == nil || len(b) != 0 {
		t.Fatal("buckets without keys")
	}
}
