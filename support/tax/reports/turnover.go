package reports

import "app/support/tax/decimal"

type TurnoverClass string

const (
	TurnoverIncluded TurnoverClass = "domestic_included"
	TurnoverExcluded TurnoverClass = "domestic_excluded"
	TurnoverOutside  TurnoverClass = "outside_cz"
)

var TurnoverClasses = []TurnoverClass{TurnoverIncluded, TurnoverExcluded, TurnoverOutside}

type TurnoverRow struct {
	Class         *TurnoverClass
	Documents     int
	ExcludedPart  decimal.Money
	Amount        decimal.Money
	ReverseCharge bool
	Abroad        bool
}

type TurnoverOptions struct {
	Adjustment decimal.Money
	Rows       []TurnoverRow
	Limit      decimal.Money
}

type TurnoverSummary struct {
	Confirmed       decimal.Money
	Provisional     decimal.Money
	Unreviewed      decimal.Money
	UnreviewedCount int
	Amount          decimal.Money
	Exceeded        bool
	Share           decimal.Money
	Total           decimal.Money
	ReverseCharge   decimal.Money
	Abroad          decimal.Money
}

func Turnover(opts TurnoverOptions) TurnoverSummary {
	all, rc, abroad := decimal.ZeroMoney(), decimal.ZeroMoney(), decimal.ZeroMoney()
	confirmed, provisional, unreviewed := opts.Adjustment.OrZero(), decimal.ZeroMoney(), decimal.ZeroMoney()
	count := 0
	for _, r := range opts.Rows {
		if r.Class == nil {
			count += r.Documents
			unreviewed = unreviewed.Plus(r.Amount)
			if !r.ReverseCharge {
				provisional = provisional.Plus(r.Amount)
			}
		} else if *r.Class == TurnoverIncluded {
			confirmed = confirmed.Plus(r.Amount).Minus(r.ExcludedPart.OrZero())
		}
		all = all.Plus(r.Amount)
		if r.ReverseCharge {
			rc = rc.Plus(r.Amount)
		} else if r.Abroad {
			abroad = abroad.Plus(r.Amount)
		}
	}
	s := TurnoverSummary{Total: all.Round(), ReverseCharge: rc.Round(), Abroad: abroad.Round(), Amount: confirmed.Plus(provisional).Round(),
		Confirmed: confirmed.Round(), Provisional: provisional.Round(), Unreviewed: unreviewed.Round(), UnreviewedCount: count}
	limit := opts.Limit.OrZero()
	s.Exceeded = s.Amount.Compare(limit.Amount) > 0
	s.Share = decimal.ZeroMoney()
	if !limit.IsZero() {
		share := decimal.Proportion(decimal.Share{Amount: hundred, Part: s.Amount.Amount, Total: limit.Amount})
		s.Share = decimal.NewMoney(decimal.Min(share, hundred)).Round()
	}
	return s
}
