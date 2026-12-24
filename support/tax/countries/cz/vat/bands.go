package vat

import (
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type BandAmount struct {
	Base decimal.Money
	VAT  decimal.Money
}

type Bands struct {
	B1 BandAmount
	B2 BandAmount
	B3 BandAmount
}

func (b Bands) Any() bool {
	for _, x := range []BandAmount{b.B1, b.B2, b.B3} {
		if !x.Base.IsZero() || !x.VAT.IsZero() {
			return true
		}
	}
	return false
}

func sumRows(rows []Row, pick func(Row) decimal.Money) decimal.Money {
	s := decimal.ZeroMoney()
	for _, r := range rows {
		s = s.Plus(pick(r))
	}
	return s
}

func grossOf(d Document) decimal.Money {
	return sumRows(d.Rows, func(r Row) decimal.Money { return r.Base.Plus(r.VAT) })
}

func totalBase(d Document) decimal.Money {
	return sumRows(d.Rows, func(r Row) decimal.Money { return r.Base })
}

func zeroBase(d Document) decimal.Money {
	return sumRows(d.Rows, func(r Row) decimal.Money {
		if !r.Rate.IsPositive() {
			return r.Base
		}
		return decimal.ZeroMoney()
	})
}

func emptyBands() Bands {
	z := BandAmount{decimal.ZeroMoney(), decimal.ZeroMoney()}
	return Bands{z, z, z}
}

func (b *Bands) band(n RateBand) *BandAmount {
	switch n {
	case BandStandard:
		return &b.B1
	case BandFirstReduced:
		return &b.B2
	case BandSecondReduced:
		return &b.B3
	}
	return nil
}

func (b Bands) plus(d Document, lookup func(num.Percentage, cal.Date) RateBand) Bands {
	on := dateOf(d)
	for _, r := range d.Rows {
		if t := b.band(lookup(r.Rate, on)); t != nil {
			t.Base = t.Base.Plus(r.Base)
			t.VAT = t.VAT.Plus(r.VAT)
		}
	}
	return b
}

func bandsOf(d Document) Bands { return emptyBands().plus(d, rateBand) }

func deductibleBands(b Bands, d Document) Bands {
	if d.VATCarLimit {
		b.B1.VAT = decimal.NewMoney(decimal.Min(b.B1.VAT.Amount, decimal.Int(420000).Rescale(decimal.MoneyScale)))
	}
	if d.DeductionPercent == nil || *d.DeductionPercent == 100 {
		return b
	}
	share := num.MakePercentage(int64(*d.DeductionPercent), 2)
	for _, band := range []*BandAmount{&b.B1, &b.B2, &b.B3} {
		band.Base = decimal.NewMoney(share.Of(band.Base.Amount).Rescale(decimal.MoneyScale))
		band.VAT = decimal.NewMoney(share.Of(band.VAT.Amount).Rescale(decimal.MoneyScale))
	}
	return b
}
