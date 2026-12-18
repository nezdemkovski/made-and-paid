package models

import "go.laravel.com/date"

type ListPeriod string

const (
	PeriodThisMonth   ListPeriod = "this_month"
	PeriodLastMonth   ListPeriod = "last_month"
	PeriodThisQuarter ListPeriod = "this_quarter"
	PeriodLastQuarter ListPeriod = "last_quarter"
	PeriodThisYear    ListPeriod = "this_year"
	PeriodLastYear    ListPeriod = "last_year"
)

var ListPeriods = []ListPeriod{PeriodThisMonth, PeriodLastMonth, PeriodThisQuarter, PeriodLastQuarter, PeriodThisYear, PeriodLastYear}

func (p ListPeriod) Range(today date.Date) (from, until date.Date) {
	month := date.Date{Year: today.Year, Month: today.Month, Day: 1}
	quarter := date.Date{Year: today.Year, Month: (today.Month-1)/3*3 + 1, Day: 1}
	year := date.Date{Year: today.Year, Month: 1, Day: 1}
	switch p {
	case PeriodLastMonth:
		return month.AddMonths(-1), month
	case PeriodThisQuarter:
		return quarter, quarter.AddMonths(3)
	case PeriodLastQuarter:
		return quarter.AddMonths(-3), quarter
	case PeriodThisYear:
		return year, year.AddYears(1)
	case PeriodLastYear:
		return year.AddYears(-1), year
	default:
		return month, month.AddMonths(1)
	}
}

type PeriodOption struct {
	Value ListPeriod `json:"value"`
	From  date.Date  `json:"from"`
	To    date.Date  `json:"to"`
}

func ListPeriodOptions(today date.Date) []PeriodOption {
	options := make([]PeriodOption, len(ListPeriods))
	for i, p := range ListPeriods {
		from, until := p.Range(today)
		options[i] = PeriodOption{Value: p, From: from, To: until.AddDays(-1)}
	}
	return options
}
