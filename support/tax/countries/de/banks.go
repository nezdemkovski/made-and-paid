package de

import (
	_ "embed"
	"strings"

	"github.com/invopop/gobl/pay"

	"app/support/tax/country"
)

//go:embed banks.tsv
var banks string

func (Germany) DomesticBankAccount(number string) (country.BankAccount, bool) {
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
