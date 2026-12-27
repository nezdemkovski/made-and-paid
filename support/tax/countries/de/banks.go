package de

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/invopop/gobl/pay"
	"go.laravel.com/date"

	"app/support/tax/country"
)

//go:embed banks.tsv
var banks string

type bankDirectory struct {
	from, until date.Date
	rows        string
}

var directory = mustLoadBankDirectory(banks)

func mustLoadBankDirectory(raw string) bankDirectory {
	header, rows, _ := strings.Cut(raw, "\n")
	fields := strings.Split(header, "\t")
	if len(fields) != 4 || fields[0] != "#" || !strings.HasPrefix(fields[3], "https://www.bundesbank.de/") {
		panic(fmt.Sprintf("bank directory header %q", header))
	}
	from, err := date.Parse(fields[1])
	if err != nil {
		panic(err)
	}
	until, err := date.Parse(fields[2])
	if err != nil || until.Before(from) {
		panic(fmt.Sprintf("bank directory validity %q", header))
	}
	return bankDirectory{from, until, rows}
}

func BankDirectoryValidity() (date.Date, date.Date) { return directory.from, directory.until }

func (Germany) DomesticBankAccount(number string, today date.Date) (country.BankAccount, bool) {
	if today.Before(directory.from) || today.After(directory.until) {
		return country.BankAccount{}, false
	}
	iban := strings.ToUpper(strings.Join(strings.Fields(number), ""))
	if len(iban) != 22 || !strings.HasPrefix(iban, "DE") || !pay.IsIBAN.Check(iban) || strings.Trim(iban[2:], "0123456789") != "" {
		return country.BankAccount{}, false
	}
	for row := range strings.SplitSeq(directory.rows, "\n") {
		code, fields, _ := strings.Cut(row, "\t")
		if code == iban[4:12] {
			bic, name, _ := strings.Cut(fields, "\t")
			return country.BankAccount{Number: number, Name: name, IBAN: iban, BIC: bic, Valid: true}, true
		}
	}
	return country.BankAccount{}, false
}
