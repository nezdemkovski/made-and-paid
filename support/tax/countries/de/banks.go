package de

import (
	_ "embed"
	"strings"

	"github.com/invopop/gobl/pay"
	"go.laravel.com/date"

	"app/support/tax/country"
)

//go:embed banks.tsv
var banks string

func (Germany) DomesticBankAccount(number string, today date.Date) (country.BankAccount, bool) {
	if today.Before(date.Date{Year: 2026, Month: 12, Day: 7}) || today.After(date.Date{Year: 2027, Month: 3, Day: 7}) {
		return country.BankAccount{}, false
	}
	iban := strings.ToUpper(strings.Join(strings.Fields(number), ""))
	if len(iban) != 22 || !strings.HasPrefix(iban, "DE") || !pay.IsIBAN.Check(iban) || strings.Trim(iban[2:], "0123456789") != "" {
		return country.BankAccount{}, false
	}
	for row := range strings.SplitSeq(banks, "\n") {
		code, fields, _ := strings.Cut(row, "\t")
		if code == iban[4:12] {
			bic, name, _ := strings.Cut(fields, "\t")
			return country.BankAccount{Number: number, Name: name, IBAN: iban, BIC: bic, Valid: true}, true
		}
	}
	return country.BankAccount{}, false
}
