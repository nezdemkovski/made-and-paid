package statements

import (
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/date"
)

var (
	gpcHeader   = regexp.MustCompile(`^\s*074\d{16}`)
	lineBreak   = regexp.MustCompile(`\r?\n`)
	fourDigits  = regexp.MustCompile(`^\d{4}$`)
	gpcMinWidth = 97
)

func IsGPC(text string) bool {
	return gpcHeader.MatchString(text)
}

func ParseGPC(text string) []StatementLine {
	var lines []StatementLine
	for _, raw := range lineBreak.Split(text, -1) {
		record := []rune(strings.TrimRight(raw, " \t\r\n"))
		if !strings.HasPrefix(string(record), "075") || len(record) < gpcMinWidth {
			continue
		}
		at := func(from, to int) string {
			return string(record[from-1 : min(to, len(record))])
		}
		hellers := at(49, 60)
		hellers = strings.Repeat("0", max(0, 3-len(hellers))) + hellers
		code := at(61, 61)
		sign := ""
		if code == "1" || code == "5" {
			sign = "-"
		}
		paidOn, ok := gpcDate(at(92, 97))
		if !ok {
			continue
		}
		amount, ok := decimal(sign, hellers[:len(hellers)-2], hellers[len(hellers)-2:])
		if !ok {
			continue
		}
		vs := strings.TrimLeft(strings.TrimSpace(at(62, 71)), "0")
		document := strings.TrimSpace(at(36, 48))
		if document == "" {
			document = "-"
		}
		cents := strings.TrimLeft(hellers, "0")
		if cents == "" {
			cents = "0"
		}
		lines = append(lines, StatementLine{
			PaidOn:              paidOn,
			Amount:              amount,
			PaymentReference:    optional(vs),
			Counterparty:        optional(strings.TrimSpace(at(98, 117))),
			CounterpartyAccount: gpcAccount(at(20, 35), at(74, 77)),
			ExternalID:          fmt.Sprintf("gpc:%s:%s:%s%s:%s", document, paidOn, sign, cents, vs),
		})
	}
	return lines
}

func gpcDate(ddmmyy string) (date.Date, bool) {
	if len(ddmmyy) != 6 {
		return date.Date{}, false
	}
	century := "20"
	if ddmmyy[4:6] >= "70" {
		century = "19"
	}
	d, err := date.Parse(century + ddmmyy[4:6] + "-" + ddmmyy[2:4] + "-" + ddmmyy[0:2])
	return d, err == nil
}

func gpcAccount(digits, bankCode string) *string {
	raw := strings.TrimLeft(digits, "0")
	if raw == "" {
		return nil
	}
	number, prefix := raw, ""
	if len(raw) > 10 {
		number, prefix = raw[len(raw)-10:], strings.TrimLeft(raw[:len(raw)-10], "0")
	}
	account := strings.TrimLeft(number, "0")
	if prefix != "" {
		account = prefix + "-" + account
	}
	if fourDigits.MatchString(bankCode) && bankCode != "0000" {
		account += "/" + bankCode
	}
	return &account
}
