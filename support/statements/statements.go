package statements

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"golang.org/x/text/encoding/charmap"
)

type StatementLine struct {
	PaidOn              date.Date       `json:"paid_on"`
	Amount              numeric.Decimal `json:"amount"`
	PaymentReference    *string         `json:"payment_reference"`
	Counterparty        *string         `json:"counterparty"`
	CounterpartyAccount *string         `json:"counterparty_account"`
	Note                *string         `json:"note"`
	LegacyFirstID       string          `json:"-"`
	ExternalID          string          `json:"-"`
}

var nonDigits = regexp.MustCompile(`\D`)

func Decode(content []byte) string {
	if utf8.Valid(content) {
		return strings.TrimPrefix(string(content), "\ufeff")
	}
	var text strings.Builder
	text.Grow(len(content))
	for _, b := range content {
		text.WriteRune(charmap.Windows1250.DecodeByte(b))
	}
	return text.String()
}

func PaymentReference(raw string) string {
	return strings.TrimLeft(nonDigits.ReplaceAllString(raw, ""), "0")
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func decimal(sign, integer, fraction string) (numeric.Decimal, bool) {
	integer = strings.TrimLeft(integer, "0")
	if integer == "" {
		integer = "0"
	}
	text := integer
	if fraction != "" {
		text += "." + fraction
	}
	d, err := numeric.Parse(text)
	if err != nil {
		return numeric.Decimal{}, false
	}
	if sign == "-" && !d.IsZero() {
		d, err = numeric.Parse("-" + text)
	}
	return d, err == nil
}

func FullReference(raw string) string {
	return strings.ToUpper(strings.Join(strings.Fields(raw), ""))
}

func valueOfReference(line StatementLine) string {
	if line.PaymentReference == nil {
		return ""
	}
	return *line.PaymentReference
}
