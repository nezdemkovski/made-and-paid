package documents

import (
	"strings"

	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
)

const nbsp = " "

type numberStyle struct {
	group, decimal string
	symbols        map[string]string
	symbolFirst    bool
}

func styleOf(l models.Language) numberStyle {
	f := l.Tag().Format()
	return numberStyle{group: f.Group, decimal: f.Decimal, symbols: f.Symbols, symbolFirst: f.SymbolFirst}
}

func FormatMoney(amount numeric.Decimal, currency string, l models.Language) string {
	places := int(money.Precision(currency))
	return styleOf(l).currency(amount, currency, places, places)
}

func formatUnitPrice(amount numeric.Decimal, currency string, l models.Language) string {
	return styleOf(l).currency(amount, currency, int(money.Precision(currency)), amount.Scale())
}

func (s numberStyle) currency(amount numeric.Decimal, currency string, minFraction, maxFraction int) string {
	sign, digits := split(s.number(amount, minFraction, maxFraction))
	symbol, known := s.symbols[currency]
	if !known {
		symbol = currency
	}
	if !s.symbolFirst {
		return sign + digits + nbsp + symbol
	}
	if !known {
		return sign + symbol + nbsp + digits
	}
	return sign + symbol + digits
}

func FormatQuantity(q numeric.Decimal, l models.Language) string {
	return styleOf(l).number(q, 0, 3)
}

func formatRate(rate numeric.Decimal, l models.Language) string {
	return styleOf(l).number(rate, 0, 6)
}

func (s numberStyle) number(d numeric.Decimal, minFraction, maxFraction int) string {
	text := d.Round(maxFraction).String()
	sign := ""
	if strings.HasPrefix(text, "-") {
		sign, text = "-", text[1:]
	}
	whole, fraction, _ := strings.Cut(text, ".")
	fraction = strings.TrimRight(fraction, "0")
	for len(fraction) < minFraction {
		fraction += "0"
	}
	out := sign + grouped(whole, s.group)
	if fraction != "" {
		out += s.decimal + fraction
	}
	return out
}

func grouped(whole, separator string) string {
	var b strings.Builder
	for i, c := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(separator)
		}
		b.WriteRune(c)
	}
	return b.String()
}

func split(n string) (string, string) {
	if strings.HasPrefix(n, "-") {
		return "-", n[1:]
	}
	return "", n
}
