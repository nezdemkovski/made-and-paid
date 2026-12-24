package reports

type PeriodOptions struct {
	Ledger
	Year   int
	Period Period
	No     int
}

type HistoryRow struct {
	Year int
	Key  string
	Totals
}

type PeriodSummary struct {
	Key     string
	No      int
	From    string
	To      string
	Totals  Totals
	Tags    []TagSum
	History []HistoryRow
}

func PeriodReport(opts PeriodOptions) PeriodSummary {
	key := periodKey(opts.Year, opts.Period, opts.No)
	span := spanOf(key)
	l := Ledger{Income: inSpan(opts.Income, span), Costs: inSpan(opts.Costs, span)}
	s := PeriodSummary{Key: key, No: opts.No, From: span.From, To: span.To}
	if opts.Period == Years {
		s.No = 1
	}
	s.Totals = Sums{total(l.Income), total(l.Costs)}.totals()
	s.Tags = tagSums(l)
	for i := range historyYears {
		y := opts.Year - historyYears + 1 + i
		k := periodKey(y, opts.Period, opts.No)
		sp := spanOf(k)
		s.History = append(s.History, HistoryRow{y, k, Sums{total(inSpan(opts.Income, sp)), total(inSpan(opts.Costs, sp))}.totals()})
	}
	return s
}
