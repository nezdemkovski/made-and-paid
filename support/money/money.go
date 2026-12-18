package money

import (
	"fmt"
	"strings"

	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"go.laravel.com/numeric"
)

func ToAmount(d numeric.Decimal) (num.Amount, error) {
	a, err := num.AmountFromString(d.String())
	if err != nil {
		return num.Amount{}, fmt.Errorf("money: amount %s: %w", d, err)
	}
	return a, nil
}

func MustAmount(d numeric.Decimal) num.Amount {
	a, err := ToAmount(d)
	if err != nil {
		panic(err)
	}
	return a
}

func FromAmount(a num.Amount) numeric.Decimal { return numeric.New(a.Value(), int32(a.Exp())) }

func ToPercentage(d numeric.Decimal) (num.Percentage, error) {
	p, err := num.PercentageFromString(Plain(d) + "%")
	if err != nil {
		return num.Percentage{}, fmt.Errorf("money: rate %s: %w", d, err)
	}
	return p, nil
}

func FromPercentage(p num.Percentage) numeric.Decimal { return Trim(FromAmount(p.Amount())) }

func Trim(d numeric.Decimal) numeric.Decimal { return numeric.MustParse(Plain(d)) }

func Plain(d numeric.Decimal) string {
	s := d.String()
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if s == "-0" {
		return "0"
	}
	return s
}

func Precision(code string) int32 {
	if def := currency.Get(currency.Code(code)); def != nil {
		return int32(def.Subunits)
	}
	return 2
}

func FitsCurrency(amount numeric.Decimal, code string) bool {
	const maxWholeDigits = 12
	whole, fraction, _ := strings.Cut(Plain(amount), ".")
	return len(strings.TrimPrefix(whole, "-")) <= maxWholeDigits && len(fraction) <= int(Precision(code))
}

func WithPrecision(amount numeric.Decimal, code string) numeric.Decimal {
	return FromAmount(MustAmount(Trim(amount)).Rescale(uint32(Precision(code))))
}
