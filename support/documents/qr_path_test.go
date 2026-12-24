package documents

import "testing"

func TestQRPathKeepsWhiteGapsAndCentersEachRow(t *testing.T) {
	grid := [][]bool{
		{true, true, false, true},
		{false, false, false, false},
		{false, true, true, false},
		{false, false, false, true},
	}
	if got := qrPath(grid); got != "M0 0.5h2m1 0h1M1 2.5h2M3 3.5h1" {
		t.Fatal(got)
	}
}
