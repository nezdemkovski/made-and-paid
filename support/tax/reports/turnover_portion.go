package reports

import "go.laravel.com/numeric"

func ValidTurnoverPortion(class *TurnoverClass, subtotal, portion numeric.Decimal) bool {
	return class != nil && *class == TurnoverIncluded && !portion.IsZero() &&
		portion.Sign() == subtotal.Sign() && portion.Abs().Cmp(subtotal.Abs()) <= 0
}
