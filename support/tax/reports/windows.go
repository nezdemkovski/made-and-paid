package reports

func YearWindow(year int, period Period) Span {
	keys := reportKeys(year, period)
	return Span{spanOf(prevKeyOf(keys[0], period)).From, spanOf(keys[len(keys)-1]).To}
}

func PeriodSpan(year int, period Period, no int) Span {
	return spanOf(periodKey(year, period, no))
}

func PeriodWindow(year int, period Period, no int) Span {
	return Span{PeriodSpan(year-historyYears+1, period, no).From, PeriodSpan(year, period, no).To}
}

func TagWindow(year int, period Period) Span {
	if period == "" {
		period = Months
	}
	return Span{spanOf(reportKeys(year, period)[0]).From, yearSpan(year).To}
}

func MonthlyWindow(year int) Span { return yearSpan(year) }

func BucketsWindow(keys []string) Span {
	return Span{spanOf(keys[0]).From, spanOf(keys[len(keys)-1]).To}
}
