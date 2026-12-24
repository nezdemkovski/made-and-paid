package decimal

import (
	"fmt"
	"strings"

	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
)

const (
	MoneyScale    = 2
	QuantityScale = 3
	RateScale     = 6

	mulRoom = 6
	divRoom = 8
)

type Money struct {
	num.Amount
	unit currency.Code
}

func (m Money) In(unit currency.Code) Money {
	m.unit = unit
	return m
}

func (m Money) Scale() uint32 {
	if def := currency.Get(m.unit); def != nil {
		return def.Subunits
	}
	return MoneyScale
}

func NewMoney(a num.Amount) Money { return Money{Amount: a} }

func ZeroMoney() Money { return NewMoney(Zero()) }

func (m Money) MarshalJSON() ([]byte, error) { return []byte(m.Round().String()), nil }

func (m *Money) UnmarshalJSON(data []byte) error {
	a, err := num.AmountFromString(strings.Trim(string(data), `"`))
	if err != nil {
		return err
	}
	m.Amount = a
	return nil
}

func (m Money) Plus(o Money) Money {
	if m.unit == "" {
		m.unit = o.unit
	}
	m.Amount = Add(m.Amount, o.Amount)
	return m
}

func (m Money) Minus(o Money) Money {
	if m.unit == "" {
		m.unit = o.unit
	}
	m.Amount = Sub(m.Amount, o.Amount)
	return m
}

func (m Money) OrZero() Money {
	if m.Amount == (num.Amount{}) {
		return ZeroMoney().In(m.unit)
	}
	return m
}

func (m Money) Round() Money {
	m.Amount = m.Amount.Rescale(m.Scale())
	return m
}

type Quantity struct{ num.Amount }

func NewQuantity(a num.Amount) Quantity { return Quantity{a} }

func (q Quantity) MarshalJSON() ([]byte, error) {
	return []byte(strings.TrimRight(strings.TrimRight(q.Rescale(QuantityScale).String(), "0"), ".")), nil
}

func (q *Quantity) UnmarshalJSON(data []byte) error {
	a, err := num.AmountFromString(strings.Trim(string(data), `"`))
	if err != nil {
		return err
	}
	q.Amount = a
	return nil
}

func Zero() num.Amount { return num.MakeAmount(0, MoneyScale) }

func Int(n int) num.Amount { return num.MakeAmount(int64(n), 0) }

func MustParse(s string) num.Amount {
	a, err := num.AmountFromString(s)
	if err != nil {
		panic(fmt.Errorf("decimal: %w", err))
	}
	return a
}

func Add(a, b num.Amount) num.Amount { return a.MatchPrecision(b).Add(b) }

func Sub(a, b num.Amount) num.Amount { return a.MatchPrecision(b).Subtract(b) }

func Mul(a, b num.Amount) num.Amount { return a.Upscale(mulRoom).Multiply(b) }

func Div(a, b num.Amount) num.Amount { return a.Upscale(divRoom).Divide(b) }

func Min(a, b num.Amount) num.Amount {
	if a.Compare(b) < 0 {
		return a
	}
	return b
}

func Max(a, b num.Amount) num.Amount {
	if a.Compare(b) > 0 {
		return a
	}
	return b
}

func Ceil(a num.Amount) num.Amount {
	r := a.Rescale(0)
	if r.Compare(a) < 0 {
		r = r.Add(num.MakeAmount(1, 0))
	}
	return r
}

func Sum(amounts ...num.Amount) num.Amount {
	total := Zero()
	for _, amount := range amounts {
		total = Add(total, amount)
	}
	return total
}

func IncludedVAT(gross num.Amount, rate num.Percentage) num.Amount {
	return rate.From(gross.Upscale(4)).Rescale(gross.Exp())
}
