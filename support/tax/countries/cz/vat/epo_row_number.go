package vat

const (
	recapLastRow     = 99
	sixDigitLastRow  = 999_999
	nineDigitLastRow = 999_999_999
)

func epoRowNumber(index, last int) int {
	if index >= last {
		return 0
	}
	return index + 1
}
