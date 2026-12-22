package documents

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/invopop/gobl/currency"
	"go.laravel.com/numeric"

	"app/languages"
	"app/models"
	"app/support/money"
)

var (
	czOnes     = []string{"", "jedna", "dvě", "tři", "čtyři", "pět", "šest", "sedm", "osm", "devět"}
	czTeens    = []string{"deset", "jedenáct", "dvanáct", "třináct", "čtrnáct", "patnáct", "šestnáct", "sedmnáct", "osmnáct", "devatenáct"}
	czTens     = []string{"", "", "dvacet", "třicet", "čtyřicet", "padesát", "šedesát", "sedmdesát", "osmdesát", "devadesát"}
	czHundreds = []string{"", "sto", "dvě stě", "tři sta", "čtyři sta", "pět set", "šest set", "sedm set", "osm set", "devět set"}
	enOnes     = []string{
		"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen",
		"fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen",
	}
	enTens = []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
)

type spelling func(negative bool, whole, minor int64, code, fraction string) string

var spellings = map[languages.Tag]spelling{
	models.LanguageCzech.Tag(): czechAmount,
	languages.English:          englishAmount,
}

func AmountInWords(amount numeric.Decimal, code string, language models.Language) string {
	amount = money.WithPrecision(amount, code)
	whole, minor := wholeAndMinor(amount)
	negative := amount.Sign() < 0
	fraction := strconv.FormatInt(minor, 10) + "/1" + strings.Repeat("0", amount.Scale())
	for _, tag := range language.Tag().Lineage() {
		if spell, ok := spellings[tag]; ok {
			return capitalize(spell(negative, whole, minor, code, fraction))
		}
	}
	return ""
}

func czechAmount(negative bool, whole, minor int64, code, fraction string) string {
	crowns := currency.Code(code) == currency.CZK
	unit := code
	if crowns {
		unit = czScale(whole, "koruna česká", "koruny české", "korun českých")
	}
	tail := ""
	switch {
	case minor > 0 && crowns:
		tail = " a " + strconv.FormatInt(minor, 10) + " " + czScale(minor, "haléř", "haléře", "haléřů")
	case minor > 0:
		tail = " " + fraction
	}
	return signed(negative, "mínus", czWords(whole)) + " " + unit + tail
}

func englishAmount(negative bool, whole, minor int64, code, fraction string) string {
	unit := code
	if currency.Code(code) == currency.CZK {
		unit = "Czech crowns"
		if whole == 1 {
			unit = "Czech crown"
		}
	}
	tail := ""
	if minor > 0 {
		tail = " and " + fraction
	}
	return signed(negative, "minus", enWords(whole)) + " " + unit + tail
}

func signed(negative bool, minus, words string) string {
	if negative {
		return minus + " " + words
	}
	return words
}

func wholeAndMinor(amount numeric.Decimal) (int64, int64) {
	digits := strings.TrimPrefix(amount.String(), "-")
	whole, fraction, _ := strings.Cut(digits, ".")
	w, _ := strconv.ParseInt(whole, 10, 64)
	if fraction == "" {
		return w, 0
	}
	m, _ := strconv.ParseInt(fraction, 10, 64)
	return w, m
}

func czScale(n int64, one, few, many string) string {
	switch {
	case n == 1:
		return one
	case n >= 2 && n <= 4:
		return few
	}
	return many
}

func czBelowThousand(n int64, masculine bool) string {
	parts := []string{czHundreds[n/100]}
	rest := n % 100
	if rest >= 10 && rest < 20 {
		parts = append(parts, czTeens[rest-10])
	} else {
		one := czOnes[rest%10]
		switch {
		case masculine && rest%10 == 1:
			one = "jeden"
		case masculine && rest%10 == 2:
			one = "dva"
		}
		parts = append(parts, czTens[rest/10], one)
	}
	return joinWords(parts)
}

func czWords(n int64) string {
	if n == 0 {
		return "nula"
	}
	parts := []string{}
	for _, scale := range []struct {
		size           int64
		one, few, many string
		masculine      bool
	}{
		{1_000_000_000, "miliarda", "miliardy", "miliard", false},
		{1_000_000, "milion", "miliony", "milionů", true},
		{1000, "tisíc", "tisíce", "tisíc", true},
	} {
		count := n / scale.size
		n %= scale.size
		if count == 1 {
			parts = append(parts, scale.one)
		} else if count > 1 {
			parts = append(parts, czBelowThousand(count, scale.masculine), czScale(count, scale.one, scale.few, scale.many))
		}
	}
	if n > 0 {
		parts = append(parts, czBelowThousand(n, false))
	}
	return joinWords(parts)
}

func enBelowThousand(n int64) string {
	parts := []string{}
	if h := n / 100; h > 0 {
		parts = append(parts, enOnes[h]+" hundred")
	}
	if rest := n % 100; rest < 20 {
		parts = append(parts, enOnes[rest])
	} else if rest%10 == 0 {
		parts = append(parts, enTens[rest/10])
	} else {
		parts = append(parts, enTens[rest/10]+"-"+enOnes[rest%10])
	}
	return joinWords(parts)
}

func enWords(n int64) string {
	if n == 0 {
		return "zero"
	}
	parts := []string{}
	for _, scale := range []struct {
		size int64
		word string
	}{{1_000_000_000, "billion"}, {1_000_000, "million"}, {1000, "thousand"}} {
		if count := n / scale.size; count > 0 {
			parts = append(parts, enBelowThousand(count)+" "+scale.word)
		}
		n %= scale.size
	}
	if n > 0 {
		parts = append(parts, enBelowThousand(n))
	}
	return joinWords(parts)
}

func joinWords(parts []string) string {
	out := []string{}
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " ")
}

func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}
