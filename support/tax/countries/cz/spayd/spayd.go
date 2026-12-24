package spayd

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/invopop/gobl/pay"
	"golang.org/x/text/unicode/norm"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

const Format country.PaymentCodeFormat = "spayd"

const (
	header       = "SPD*1.0"
	messageLimit = 60
	amountLimit  = 10
	invoiceKind  = "Faktura"
	advanceKind  = "Zaloha"
)

var (
	currencies   = []string{"CZK", "EUR"}
	czechAccount = regexp.MustCompile(`^(?:(\d{1,6})-)?(\d{2,10})/(\d{4})$`)
	whitespace   = regexp.MustCompile(`\s`)
)

func IBAN(account string) string {
	m := czechAccount.FindStringSubmatch(whitespace.ReplaceAllString(account, ""))
	if m == nil {
		return ""
	}
	bban := m[3] + fmt.Sprintf("%06s", m[1]) + fmt.Sprintf("%010s", m[2])

	rem := 0
	for _, c := range bban + "123500" {
		rem = (rem*10 + int(c-'0')) % 97
	}
	return fmt.Sprintf("CZ%02d%s", 98-rem, bban)
}

func Encode(p country.PaymentCode) (string, bool) {
	if !slices.Contains(currencies, p.Currency) {
		return "", false
	}
	iban := whitespace.ReplaceAllString(p.IBAN, "")
	if iban == "" {
		details := Details(p.Account)
		if details == nil || !details.Valid {
			return "", false
		}
		iban = details.IBAN
	}
	if !pay.IsIBAN.Check(iban) || (p.BIC != "" && !pay.IsBIC.Check(p.BIC)) {
		return "", false
	}
	account := "ACC:" + iban
	if p.BIC != "" {
		account += "+" + p.BIC
	}
	if len(account) > len("ACC:")+46 {
		return "", false
	}
	parts := []string{header, account}
	if amount := p.Amount.Rescale(decimal.MoneyScale).String(); len(amount) <= amountLimit {
		parts = append(parts, "AM:"+amount)
	}
	parts = append(parts, "CC:"+p.Currency, "PT:IP")
	if p.Reference != "" {
		parts = append(parts, "X-VS:"+p.Reference)
	}
	message := p.Message
	if message == "" {
		kind := invoiceKind
		if p.Advance {
			kind = advanceKind
		}
		message = kind + " " + p.Number
	}
	if message = value(message); message != "" {
		parts = append(parts, "MSG:"+message)
	}
	return strings.Join(parts, "*"), true
}

func value(s string) string {
	var b strings.Builder
	n := 0
	for _, r := range norm.NFD.String(s) {
		if r >= 0x300 && r <= 0x36f || r == '*' {
			continue
		}
		if n == messageLimit {
			break
		}
		b.WriteRune(r)
		n++
	}
	return strings.TrimSpace(b.String())
}
