package decimal

import (
	"math"

	"github.com/invopop/gobl/num"
)

type Share struct {
	Amount num.Amount
	Part   num.Amount
	Total  num.Amount
}

func Proportion(s Share) num.Amount {
	return ProportionAt(s, MoneyScale)
}

func ProportionAt(s Share, scale uint32) num.Amount {
	units := func(a num.Amount, exp uint32) num.Amount {
		return num.MakeAmount(a.Abs().Rescale(exp).Value(), 0)
	}
	ratioScale := max(s.Part.Exp(), s.Total.Exp())
	total := units(s.Total, ratioScale)
	if total.IsZero() {
		return num.MakeAmount(0, scale)
	}
	amount, part := units(s.Amount, scale), units(s.Part, ratioScale)
	var rounded num.Amount
	if part.IsZero() || amount.Value() <= math.MaxInt64/part.Value() {
		rounded = amount.Multiply(part).Divide(total)
	} else {
		rounded = largeProportion(amount, part, total)
	}
	result := num.MakeAmount(rounded.Value(), scale)
	if (s.Amount.IsNegative() != s.Part.IsNegative()) != s.Total.IsNegative() {
		return result.Negate()
	}
	return result
}

type fraction struct {
	whole, remainder num.Amount
}

func (f fraction) plus(other fraction, total num.Amount) fraction {
	whole := Add(f.whole, other.whole)
	gap := Sub(total, other.remainder)
	if f.remainder.Compare(gap) >= 0 {
		return fraction{Add(whole, Int(1)), Sub(f.remainder, gap)}
	}
	return fraction{whole, Add(f.remainder, other.remainder)}
}

func largeProportion(amount, part, total num.Amount) num.Amount {
	whole := part.Divide(total)
	if whole.IsPositive() {
		whole = Sub(whole, Int(1))
	}
	remainder := Sub(part, whole.Multiply(total))
	if remainder.Compare(total) >= 0 {
		whole = Add(whole, Int(1))
		remainder = Sub(remainder, total)
	}
	sum := (fraction{whole, remainder}).times(amount, total)
	return Add(sum.whole, sum.remainder.Divide(total))
}

func (term fraction) times(amount, total num.Amount) fraction {
	var sum fraction
	for multiplier := amount.Value(); multiplier > 0; multiplier >>= 1 {
		if multiplier&1 != 0 {
			sum = sum.plus(term, total)
		}
		if multiplier > 1 {
			term = term.plus(term, total)
		}
	}
	return sum
}

type PercentageShare struct {
	Weight  num.Amount
	Percent int
	Limit   num.Amount
}

func CappedPercentages(amount, total num.Amount, shares []PercentageShare) num.Amount {
	const scale = MoneyScale + 2
	units := func(value num.Amount, places uint32) num.Amount {
		return num.MakeAmount(value.Rescale(places).Value(), 0)
	}
	denominator := units(total, MoneyScale)
	if denominator.IsZero() {
		return Zero()
	}
	available := units(amount, MoneyScale)
	var sum fraction
	for _, share := range shares {
		weight := units(share.Weight, MoneyScale)
		term := fraction{remainder: weight}.times(available, denominator)
		limit := units(share.Limit, scale)
		term.whole = Min(term.whole, limit)
		term = term.times(Int(share.Percent), denominator)
		if term.whole.Compare(limit) >= 0 {
			term = fraction{whole: limit}
		}
		sum = sum.plus(term, denominator)
	}
	return sum.withGuardDigit(denominator, scale)
}

func (f fraction) withGuardDigit(denominator num.Amount, scale uint32) num.Amount {
	const extraPlaces = 8
	digits := f.times(Int(10_000_000), denominator)
	value := digits.whole.Multiply(Int(10))
	if digits.remainder.IsPositive() {
		value = Add(value, Int(1))
	}
	return num.MakeAmount(value.Value(), scale+extraPlaces)
}
