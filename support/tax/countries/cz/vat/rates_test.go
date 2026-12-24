package vat

import (
	"testing"

	"github.com/invopop/gobl/num"
)

func TestRateBandOnTheDocumentsDate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		rate   num.Percentage
		date   string
		band   RateBand
		status RateStatus
	}{
		{pct(20), "2009-12-31", BandNone, RateUnknown}, {pct(20), "2010-01-01", BandStandard, RateValid},
		{pct(21), "2026-11-15", 1, RateValid}, {pct(12), "2026-11-15", 2, RateValid}, {pct(21), "2027-01-15", 1, RateValid},
		{pct(15), "2026-11-15", 2, RateBeforeChange}, {pct(10), "2026-11-15", 3, RateBeforeChange},
		{pct(15), "2024-01-01", 2, RateBeforeChange}, {pct(10), "2024-03-10", 3, RateBeforeChange}, {pct(15), "2025-06-01", 2, RateBeforeChange},
		{pct(15), "2023-12-31", 2, RateValid}, {pct(10), "2023-12-31", 3, RateValid},
		{pct(10), "2014-12-31", BandNone, RateUnknown}, {pct(10), "2015-01-01", BandSecondReduced, RateValid},
		{pct(21), "2016-05-01", 1, RateValid}, {pct(15), "2016-05-01", 2, RateValid}, {pct(10), "2016-05-01", 3, RateValid},
		{pct(20), "2012-05-01", 1, RateValid}, {pct(14), "2012-05-01", 2, RateValid}, {pct(10), "2011-05-01", 2, RateValid},
		{pct(0), "2026-11-15", 0, RateValid},
		{num.MakePercentage(125, 3), "2026-11-15", 0, RateUnknown}, {num.MakePercentage(215, 3), "2026-11-15", 0, RateUnknown},
		{pct(19), "2026-11-15", 0, RateUnknown}, {pct(20), "2023-05-01", 0, RateUnknown}, {pct(25), "2026-11-15", 0, RateUnknown},
		{pct(12), "2023-12-31", 0, RateUnknown}, {pct(21), "2012-05-01", 0, RateUnknown}, {pct(14), "2026-11-15", 0, RateUnknown},
	} {
		t.Run(tc.rate.String()+"/"+tc.date, func(t *testing.T) {
			t.Parallel()
			if band, status := classifyRate(tc.rate, dateOf(Document{Date: tc.date})); band != tc.band || status != tc.status {
				t.Fatalf("band %d status %d, want %d %d", band, status, tc.band, tc.status)
			}
		})
	}
}
