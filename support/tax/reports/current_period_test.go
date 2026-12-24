package reports

import (
	"testing"
	"time"
)

func TestReportQuarterChangesAtTheFirstMonthOfEachQuarter(t *testing.T) {
	for i, want := range []int{1, 1, 1, 2, 2, 2, 3, 3, 3, 4, 4, 4} {
		month := time.Month(i + 1)
		if got := CurrentPeriodNo(month, Quarters); got != want {
			t.Errorf("%s: quarter %d, want %d", month, got, want)
		}
		if CurrentPeriodNo(month, Months) != i+1 || CurrentPeriodNo(month, Years) != 1 {
			t.Errorf("%s: wrong period in monthly or annual report", month)
		}
	}
}
