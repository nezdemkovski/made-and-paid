package epc

import (
	"cmp"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/invopop/gobl/num"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

const Format country.PaymentCodeFormat = "epc"

const (
	serviceTag      = "BCD"
	version         = "002"
	encodingUTF8    = "1"
	creditTransfer  = "SCT"
	currency        = "EUR"
	nameLimit       = 70
	remittanceLimit = 140
	byteLimit       = 331
)

var (
	ibanShape  = regexp.MustCompile(`^[A-Z]{2}\d{2}[A-Z0-9]{11,30}$`)
	bicShape   = regexp.MustCompile(`^[A-Z]{6}[A-Z0-9]{2}(?:[A-Z0-9]{3})?$`)
	whitespace = regexp.MustCompile(`\s`)
	minimum    = num.MakeAmount(1, decimal.MoneyScale)
	maximum    = num.MakeAmount(99999999999, decimal.MoneyScale)
)

func Encode(p country.PaymentCode) (string, bool) {
	if p.Currency != currency {
		return "", false
	}
	iban := compact(p.IBAN)
	if !validIBAN(iban) {
		return "", false
	}
	name := text(p.Name, nameLimit)
	if name == "" {
		return "", false
	}
	amount := p.Amount.Rescale(decimal.MoneyScale)
	if amount.Compare(minimum) < 0 || amount.Compare(maximum) > 0 {
		return "", false
	}
	bic := compact(p.BIC)
	if !bicShape.MatchString(bic) {
		bic = ""
	}
	remittance := text(cmp.Or(p.Reference, p.Number)+" "+p.Message, remittanceLimit)
	lines := []string{serviceTag, version, encodingUTF8, creditTransfer, bic, name, iban, currency + amount.String(), "", "", remittance}
	code := strings.TrimRight(strings.Join(lines, "\n"), "\n")
	if len(code) > byteLimit {
		return "", false
	}
	return code, true
}

func compact(s string) string {
	return strings.ToUpper(whitespace.ReplaceAllString(s, ""))
}

func validIBAN(iban string) bool {
	if !ibanShape.MatchString(iban) {
		return false
	}
	rem := 0
	for _, c := range iban[4:] + iban[:4] {
		if c >= 'A' {
			rem = (rem*100 + int(c-'A') + 10) % 97
			continue
		}
		rem = (rem*10 + int(c-'0')) % 97
	}
	return rem == 1
}

func text(s string, limit int) string {
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:limit]))
}
