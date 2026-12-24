package inventory

import (
	"sort"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

const (
	percentScale = 1
	ratioRoom    = 8
)

var hundred = num.MakeAmount(100, 0)

type Move struct {
	ID              int
	MovedOn         string
	Quantity        decimal.Quantity
	Price           decimal.Money
	AcquisitionCost decimal.Money
	Opening         bool
}

type MoveMargin struct {
	ID     int
	Margin *decimal.Money
}

type Options struct {
	Moves       []Move
	RetailPrice decimal.Money
	PeriodIDs   []int
}

type Valuation struct {
	Quantity      decimal.Quantity
	AverageCost   *decimal.Money
	PurchaseValue *decimal.Money
	SaleValue     decimal.Money
	MarginAmount  *decimal.Money
	Margin        *decimal.Money
	Margins       []MoveMargin
	Received      decimal.Quantity
	Issued        decimal.Quantity
	AverageMargin *decimal.Money
}

func money(a num.Amount) *decimal.Money {
	m := decimal.NewMoney(a)
	return &m
}

func Value(opts Options) Valuation {
	moves := append([]Move{}, opts.Moves...)
	sort.SliceStable(moves, func(i, j int) bool {
		if moves[i].Opening != moves[j].Opening {
			return moves[i].Opening
		}
		if moves[i].MovedOn == moves[j].MovedOn {
			return moves[i].ID < moves[j].ID
		}
		return moves[i].MovedOn < moves[j].MovedOn
	})
	stock := movingAverage{quantity: num.MakeAmount(0, decimal.QuantityScale), cost: decimal.Zero()}
	inPeriod := map[int]bool{}
	for _, id := range opts.PeriodIDs {
		inPeriod[id] = true
	}
	revenue, profit := decimal.Zero(), decimal.Zero()
	margins := map[int]*decimal.Money{}
	for _, m := range moves {
		margins[m.ID] = nil
		if m.Quantity.IsPositive() {
			stock.receive(m)
			continue
		}
		if stock.average != nil && m.Price.IsPositive() {
			gain := decimal.Sub(m.Price.Amount, *stock.average)
			margins[m.ID] = margin(gain, m.Price.Amount)
			if len(inPeriod) == 0 || inPeriod[m.ID] {
				units := m.Quantity.Amount.Abs()
				revenue = decimal.Add(revenue, decimal.Mul(units, m.Price.Amount))
				profit = decimal.Add(profit, decimal.Mul(units, gain))
			}
		}
		stock.issue(m)
	}
	v := stock.valuation(opts.RetailPrice)
	received, issued := num.MakeAmount(0, decimal.QuantityScale), num.MakeAmount(0, decimal.QuantityScale)

	v.Margins = []MoveMargin{}
	for _, m := range opts.Moves {
		v.Margins = append(v.Margins, MoveMargin{m.ID, margins[m.ID]})
		if len(inPeriod) > 0 && !inPeriod[m.ID] {
			continue
		}
		if m.Quantity.IsPositive() {
			received = decimal.Add(received, m.Quantity.Amount)
			continue
		}
		issued = decimal.Add(issued, m.Quantity.Amount)
	}
	v.Received, v.Issued = decimal.NewQuantity(received), decimal.NewQuantity(issued)
	if revenue.IsPositive() {
		v.AverageMargin = margin(profit, revenue)
	}
	return v
}

func margin(profit, revenue num.Amount) *decimal.Money {
	return money(profit.Upscale(ratioRoom).Multiply(hundred).Divide(revenue).Rescale(percentScale))
}
