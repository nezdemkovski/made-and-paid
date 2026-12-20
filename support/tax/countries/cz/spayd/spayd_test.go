package spayd

import (
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestACzechAccountNumberBecomesAnIBAN(t *testing.T) {
	t.Parallel()
	for account, want := range map[string]string{
		"19-2000145399/0800": "CZ6508000000192000145399",
		"2001234567/2010":    "CZ4720100000002001234567",
		"12345678":           "",
	} {
		if got := IBAN(account); got != want {
			t.Errorf("%s: %q, want %q", account, got, want)
		}
	}
}

func TestBankSuggestionRejectsAnAllZeroAccountDespiteItsValidChecksum(t *testing.T) {
	t.Parallel()
	for _, number := range []string{"0000000000/0800", "19-0000000000/0800"} {
		if details := Details(number); details == nil || details.Valid {
			t.Errorf("%s: expected a warning for the zero account, got %+v", number, details)
		}
	}
}

func TestEncode(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		p    country.PaymentCode
		want string
	}{
		{name: "diacritics and asterisks stripped", p: country.PaymentCode{
			IBAN: "CZ65 0800 0000 1920 0014 5399", BIC: "GIBACZPX", Amount: decimal.MustParse("1308.6"), Currency: "CZK",
			Reference: "20260001", Message: "Žluťoučký kůň*",
		}, want: "SPD*1.0*ACC:CZ6508000000192000145399+GIBACZPX*AM:1308.60*CC:CZK*PT:IP*X-VS:20260001*MSG:Zlutoucky kun"},
		{name: "an account number and the default message of an advance", p: country.PaymentCode{
			Account: "2001234567/2010", Amount: decimal.MustParse("605"), Currency: "EUR", Number: "1-2026-0001", Advance: true,
		}, want: "SPD*1.0*ACC:CZ4720100000002001234567*AM:605.00*CC:EUR*PT:IP*MSG:Zaloha 1-2026-0001"},
		{name: "instant payment in crowns", p: country.PaymentCode{
			Account: "2001234567/2010", Amount: decimal.MustParse("67.48"), Currency: "CZK", Reference: "20260033", Message: "Faktura za prosinec",
		}, want: "SPD*1.0*ACC:CZ4720100000002001234567*AM:67.48*CC:CZK*PT:IP*X-VS:20260033*MSG:Faktura za prosinec"},
		{name: "instant payment in euros", p: country.PaymentCode{
			Account: "2001234567/2010", Amount: decimal.MustParse("4"), Currency: "EUR", Reference: "20260090", Message: "Faktura za prosinec",
		}, want: "SPD*1.0*ACC:CZ4720100000002001234567*AM:4.00*CC:EUR*PT:IP*X-VS:20260090*MSG:Faktura za prosinec"},
		{name: "the largest amount the format holds", p: country.PaymentCode{
			Account: "2001234567/2010", Amount: decimal.MustParse("9999999.99"), Currency: "CZK", Reference: "20260033", Message: "Faktura",
		}, want: "SPD*1.0*ACC:CZ4720100000002001234567*AM:9999999.99*CC:CZK*PT:IP*X-VS:20260033*MSG:Faktura"},
		{name: "a larger amount is left for the payer to type", p: country.PaymentCode{
			Account: "2001234567/2010", Amount: decimal.MustParse("10000000"), Currency: "CZK", Reference: "20260033", Message: "Faktura",
		}, want: "SPD*1.0*ACC:CZ4720100000002001234567*CC:CZK*PT:IP*X-VS:20260033*MSG:Faktura"},
		{name: "a larger euro amount rounded up past the limit", p: country.PaymentCode{
			Account: "2001234567/2010", Amount: decimal.MustParse("9999999.995"), Currency: "EUR", Message: "Faktura",
		}, want: "SPD*1.0*ACC:CZ4720100000002001234567*CC:EUR*PT:IP*MSG:Faktura"},
		{name: "the smallest amount", p: country.PaymentCode{
			Account: "2001234567/2010", Amount: decimal.MustParse("0.01"), Currency: "CZK", Message: "Faktura",
		}, want: "SPD*1.0*ACC:CZ4720100000002001234567*AM:0.01*CC:CZK*PT:IP*MSG:Faktura"},
		{name: "another currency", p: country.PaymentCode{IBAN: "CZ6508000000192000145399", Amount: decimal.MustParse("1"), Currency: "USD"}},
		{name: "no account", p: country.PaymentCode{Amount: decimal.MustParse("1"), Currency: "CZK"}},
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
