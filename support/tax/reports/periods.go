package reports

import (
	"fmt"
	"strconv"
	"time"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type Period string

const (
	Months   Period = "months"
	Quarters Period = "quarters"
	Years    Period = "years"
)

const (
	bucketsPerYearReport = 12
	monthsInYear         = 12
	quartersInYear       = 4
	monthsPerQuarter     = 3
	historyYears         = 5
)

var hundred = num.MakeAmount(100, 0)

type EntryKind string

const (
	EntryInvoice EntryKind = "invoice"
	EntryExpense EntryKind = "expense"
)

type Entry struct {
	Kind      EntryKind
	ID        int
	Date      string
	Amount    decimal.Money
	TagID     *int
	SubjectID *int
	Name      string
	Party     string
}

type Ledger struct {
	Income []Entry
	Costs  []Entry
}

type Span struct {
	From string
	To   string
}

func keyOf(date string, period Period) string {
	if len(date) < len("YYYY-MM") {
		return date
	}
	switch period {
	case Years:
		return date[:4]
	case Quarters:
		return fmt.Sprintf("%s-Q%d", date[:4], CurrentPeriodNo(time.Month(number(date[5:7])), Quarters))
	}
	return date[:7]
}

func prevKeyOf(key string, period Period) string {
	y := yearOf(key)
	if period == Years {
		return strconv.Itoa(y - 1)
	}
	return strconv.Itoa(y-1) + key[4:]
}

func yearOf(key string) int { return number(key[:4]) }

func number(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0
	}
	return n
}

func reportKeys(year int, period Period) []string {
	keys := make([]string, bucketsPerYearReport)
	for i := range keys {
		switch period {
		case Years:
			keys[i] = strconv.Itoa(year - bucketsPerYearReport + 1 + i)
		case Quarters:
			keys[i] = fmt.Sprintf("%d-Q%d", year-2+i/quartersInYear, i%quartersInYear+1)
		default:
			keys[i] = fmt.Sprintf("%d-%02d", year, i+1)
		}
	}
	return keys
}

func spanOf(key string) Span {
	y := yearOf(key)
	last := func(month int) int { return time.Date(y, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day() }
	if len(key) == len("YYYY-QN") && key[5] == 'Q' {
		end := number(key[6:]) * monthsPerQuarter
		return Span{fmt.Sprintf("%d-%02d-01", y, end-monthsPerQuarter+1), fmt.Sprintf("%d-%02d-%02d", y, end, last(end))}
	}
	if len(key) == len("YYYY-MM") {
		return Span{key + "-01", fmt.Sprintf("%s-%02d", key, last(number(key[5:7])))}
	}
	return Span{fmt.Sprintf("%d-01-01", y), fmt.Sprintf("%d-12-31", y)}
}

func yearSpan(year int) Span {
	return Span{fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year)}
}

func periodKey(year int, period Period, no int) string {
	switch period {
	case Years:
		return strconv.Itoa(year)
	case Quarters:
		return fmt.Sprintf("%d-Q%d", year, min(quartersInYear, max(1, no)))
	}
	return fmt.Sprintf("%d-%02d", year, min(monthsInYear, max(1, no)))
}

func sumBy(list []Entry, period Period) map[string]decimal.Money {
	out := map[string]decimal.Money{}
	for _, e := range list {
		k := keyOf(e.Date, period)
		out[k] = out[k].OrZero().Plus(e.Amount)
	}
	return out
}

func inSpan(list []Entry, s Span) []Entry {
	out := []Entry{}
	for _, e := range list {
		if e.Date >= s.From && e.Date <= s.To {
			out = append(out, e)
		}
	}
	return out
}

func total(list []Entry) decimal.Money {
	s := decimal.ZeroMoney()
	for _, e := range list {
		s = s.Plus(e.Amount)
	}
	return s
}

type change struct {
	current  decimal.Money
	previous decimal.Money
}

func (c change) percent() *decimal.Money {
	if c.previous.OrZero().IsZero() {
		return nil
	}
	p := c.previous.Amount.Abs()
	v := decimal.NewMoney(decimal.Proportion(decimal.Share{Amount: hundred, Part: decimal.Sub(c.current.Amount, c.previous.Amount), Total: p}))
	return &v
}
