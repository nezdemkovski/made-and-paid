package spayd

import (
	"strings"
	"testing"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

func TestQRRejectsInvalidDomesticAccountWithoutIBAN(t *testing.T) {
	p := country.PaymentCode{Account: "19-2000145399/0800", Currency: "CZK", Amount: decimal.MustParse("100")}
	if _, ok := Encode(p); !ok {
		t.Fatal("valid domestic account rejected")
	}
	p.Account = "12/0100"
	if d := Details(p.Account); d == nil || d.Valid {
		t.Fatal("invalid domestic check digit not detected")
	}
	if code, ok := Encode(p); ok || code != "" {
		t.Errorf("encoded invalid domestic account: %s", code)
	}
}

func TestQRMessageTruncationPreservesFieldSyntax(t *testing.T) {
	p := country.PaymentCode{Account: "19-2000145399/0800", Currency: "CZK", Amount: decimal.MustParse("100"), Message: strings.Repeat("x", 59) + " y"}
	code, ok := Encode(p)
	if !ok {
		t.Fatal("valid payment rejected")
	}
	for _, field := range strings.Split(code, "*") {
		if value, found := strings.CutPrefix(field, "MSG:"); found && strings.TrimSpace(value) != value {
			t.Errorf("truncated message has surrounding whitespace: %q", value)
		}
	}
}

func TestQRValidatesSuppliedBankIdentifiersBeforeEncoding(t *testing.T) {
	p := country.PaymentCode{IBAN: "CZ6508000000192000145399", Currency: "CZK", Amount: decimal.MustParse("1")}
	for _, tc := range []struct{ iban, bic string }{{"CZ6508000000192000145398", ""}, {p.IBAN, "BAD*CC:EUR"}} {
		p.IBAN, p.BIC = tc.iban, tc.bic
		if code, ok := Encode(p); ok || code != "" {
			t.Errorf("encoded malformed bank data %s", code)
		}
	}
}
