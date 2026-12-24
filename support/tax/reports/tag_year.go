package reports

import (
	"fmt"
	"sort"

	"app/support/tax/decimal"
)

type TagOptions struct {
	Ledger
	Year   int
	Period Period
	TagID  *int
}

type MonthRow struct {
	Key      string
	Label    string
	Income   decimal.Money
	Expenses decimal.Money
	Profit   decimal.Money
}

type DocumentSum struct {
	Kind        EntryKind
	ID          int
	Date        string
	AmountLocal decimal.Money
}

type TagYear struct {
	Months    []MonthRow
	Totals    Totals
	Tags      []TagSum
	Documents []DocumentSum
}

func hasTag(e Entry, tag *int) bool {
	return (e.TagID == nil && tag == nil) || (e.TagID != nil && tag != nil && *e.TagID == *tag)
}

func withTag(list []Entry, tag *int) []Entry {
	out := []Entry{}
	for _, e := range list {
		if hasTag(e, tag) {
			out = append(out, e)
		}
	}
	return out
}

func Tag(opts TagOptions) TagYear {
	span := yearSpan(opts.Year)
	yi, ye := inSpan(opts.Income, span), inSpan(opts.Costs, span)
	inc, exp := withTag(yi, opts.TagID), withTag(ye, opts.TagID)
	period := opts.Period
	if period == "" {
		period = Months
	}
	var t TagYear
	im, em := sumBy(withTag(opts.Income, opts.TagID), period), sumBy(withTag(opts.Costs, opts.TagID), period)
	for _, key := range reportKeys(opts.Year, period) {
		i, e := im[key].Round(), em[key].Round()
		t.Months = append(t.Months, MonthRow{key, key, i, e, i.Minus(e).Round()})
	}
	t.Totals = Sums{total(inc), total(exp)}.totals()
	t.Tags = tagSums(Ledger{Income: yi, Costs: ye})
	docs := map[string]*DocumentSum{}
	var order []string
	for _, e := range append(append([]Entry{}, inc...), exp...) {
		k := fmt.Sprintf("%s:%d", e.Kind, e.ID)
		d, ok := docs[k]
		if !ok {
			d = &DocumentSum{Kind: e.Kind, ID: e.ID, Date: e.Date, AmountLocal: decimal.ZeroMoney()}
			docs[k] = d
			order = append(order, k)
		}
		d.AmountLocal = d.AmountLocal.Plus(e.Amount)
		if e.Date > d.Date {
			d.Date = e.Date
		}
	}
	t.Documents = []DocumentSum{}
	for _, k := range order {
		d := *docs[k]
		d.AmountLocal = d.AmountLocal.Round()
		t.Documents = append(t.Documents, d)
	}
	sort.SliceStable(t.Documents, func(i, j int) bool {
		a, c := t.Documents[i], t.Documents[j]
		if a.Date == c.Date {
			return a.ID > c.ID
		}
		return a.Date > c.Date
	})
	return t
}
