package decimal

import (
	"go.laravel.com/numeric"

	"app/support/money"
)

func (m Money) Numeric() numeric.Decimal { return money.FromAmount(m.Round().Amount) }

func NumericOf(m *Money) *numeric.Decimal {
	if m == nil {
		return nil
	}
	d := m.Numeric()
	return &d
}

func FromNumeric(d numeric.Decimal) Money { return NewMoney(money.MustAmount(d)) }
