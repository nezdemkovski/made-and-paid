package spayd

import (
	"strings"
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestAccountAndAmountBoundariesPreserveQRFields(t *testing.T) {
	t.Parallel()
	for _, account := range []string{"19-2000145399/0800", "000019-2000145399/0800"} {
		for _, currency := range []string{"CZK", "EUR"} {
			for _, tc := range []struct{ amount, field string }{
				{"0.01", "*AM:0.01"}, {"9999999.99", "*AM:9999999.99"}, {"10000000", ""},
			} {
				for _, size := range []int{59, 60, 61} {
					code, ok := Encode(country.PaymentCode{Account: account, Currency: currency, Amount: decimal.MustParse(tc.amount), Reference: "1234567890", Message: "*" + strings.Repeat("Ž", size)})
					want := "SPD*1.0*ACC:CZ6508000000192000145399" + tc.field + "*CC:" + currency + "*PT:IP*X-VS:1234567890*MSG:" + strings.Repeat("Z", min(60, size))
					if !ok || code != want {
						t.Fatalf("%s %s %s message %d: %q, want %q", account, currency, tc.amount, size, code, want)
					}
				}
			}
		}
	}
}

func TestAccountPrefixAndMainNumberMustPassSeparately(t *testing.T) {
	t.Parallel()
	for _, prefix := range []string{"19", "18"} {
		for _, number := range []string{"2000145399", "2000145398", "0000000000"} {
			details := Details(prefix + "-" + number + "/0800")
			valid := prefix == "19" && number == "2000145399"
			if details == nil || details.Valid != valid {
				t.Errorf("%s-%s: %+v, want valid %t", prefix, number, details, valid)
			}
		}
	}
}
