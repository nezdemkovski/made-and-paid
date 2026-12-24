package reports

import "app/support/tax/decimal"

type BucketsOptions struct {
	Ledger
	Unpaid []Entry
	Keys   []string
	Period Period
}

type Bucket struct {
	Key      string
	Income   decimal.Money
	Expenses decimal.Money
	Profit   decimal.Money
	Unpaid   decimal.Money
}

func Buckets(opts BucketsOptions) []Bucket {
	inc, exp, unpaid := sumBy(opts.Income, opts.Period), sumBy(opts.Costs, opts.Period), sumBy(opts.Unpaid, opts.Period)
	out := make([]Bucket, 0, len(opts.Keys))
	for _, k := range opts.Keys {
		i, e := inc[k].Round(), exp[k].Round()
		out = append(out, Bucket{k, i, e, i.Minus(e).Round(), unpaid[k].Round()})
	}
	return out
}
