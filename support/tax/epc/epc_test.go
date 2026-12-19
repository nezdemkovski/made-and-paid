package epc

import (
	"strings"
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestEncode(t *testing.T) {
	t.Parallel()
	const iban = "DE89370400440532013000"
	wide := strings.Repeat("Ž", 70)
	for _, tc := range []struct {
		name string
		p    country.PaymentCode
		want string
	}{
		{name: "a spaced account, the reference and the message", p: country.PaymentCode{
			IBAN: "de89 3704 0044 0532 0130 00", BIC: "cobadeffxxx", Name: "Müller & Söhne GmbH", Amount: decimal.MustParse("1308.6"), Currency: "EUR",
			Reference: "20260001", Number: "2026-0001", Message: "ACME S.R.O.",
		}, want: "BCD\n002\n1\nSCT\nCOBADEFFXXX\nMüller & Söhne GmbH\nDE89370400440532013000\nEUR1308.60\n\n\n20260001 ACME S.R.O."},
		{name: "the document number without a reference", p: country.PaymentCode{
			IBAN: iban, Name: "Atelier", Amount: decimal.MustParse("0.01"), Currency: "EUR", Number: "2026-0007",
		}, want: "BCD\n002\n1\nSCT\n\nAtelier\nDE89370400440532013000\nEUR0.01\n\n\n2026-0007"},
		{name: "nothing to remit and a malformed bank code", p: country.PaymentCode{
			IBAN: iban, BIC: "COBA", Name: "Atelier", Amount: decimal.MustParse("999999999.99"), Currency: "EUR",
		}, want: "BCD\n002\n1\nSCT\n\nAtelier\nDE89370400440532013000\nEUR999999999.99"},
		{name: "a long name on several lines", p: country.PaymentCode{
			IBAN: "CZ6508000000192000145399", Name: " Žluťoučký\nkůň " + wide, Amount: decimal.MustParse("5"), Currency: "EUR",
		}, want: "BCD\n002\n1\nSCT\n\nŽluťoučký kůň " + strings.Repeat("Ž", 56) + "\nCZ6508000000192000145399\nEUR5.00"},
		{name: "another currency", p: country.PaymentCode{IBAN: iban, Name: "Atelier", Amount: decimal.MustParse("5"), Currency: "CZK"}},
		{name: "no account", p: country.PaymentCode{Account: "2001234567/2010", Name: "Atelier", Amount: decimal.MustParse("5"), Currency: "EUR"}},
		{name: "a mistyped account", p: country.PaymentCode{IBAN: "DE89370400440532013001", Name: "Atelier", Amount: decimal.MustParse("5"), Currency: "EUR"}},
		{name: "no beneficiary", p: country.PaymentCode{IBAN: iban, Name: " \n", Amount: decimal.MustParse("5"), Currency: "EUR"}},
		{name: "less than a cent", p: country.PaymentCode{IBAN: iban, Name: "Atelier", Amount: decimal.MustParse("0.004"), Currency: "EUR"}},
		{name: "above the largest transfer", p: country.PaymentCode{IBAN: iban, Name: "Atelier", Amount: decimal.MustParse("1000000000"), Currency: "EUR"}},
		{name: "more bytes than a code holds", p: country.PaymentCode{
			IBAN: iban, Name: wide, Amount: decimal.MustParse("5"), Currency: "EUR", Message: strings.Repeat("Ž", 140),
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, ok := Encode(tc.p)
			if got != tc.want || ok != (tc.want != "") {
				t.Fatalf("%q %v, want %q", got, ok, tc.want)
			}
		})
	}
}
