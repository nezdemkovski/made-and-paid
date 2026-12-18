package spayd

import "strings"

type BankDetails struct {
	Number string `json:"number"`
	IBAN   string `json:"iban"`
	BIC    string `json:"swift_bic"`
	Valid  bool   `json:"valid"`
}

func Details(number string) *BankDetails {
	iban := IBAN(number)
	if iban == "" {
		return nil
	}
	prefix, account := iban[8:14], iban[14:]
	return &BankDetails{Number: number, IBAN: iban, BIC: bankIdentifiers[iban[4:8]], Valid: validPart(prefix) && validPart(account) && strings.Trim(account, "0") != ""}
}

func validPart(digits string) bool {
	weights := [...]int{6, 3, 7, 9, 10, 5, 8, 4, 2, 1}
	sum := 0
	for i, digit := range digits {
		sum += int(digit-'0') * weights[len(weights)-len(digits)+i]
	}
	return sum%11 == 0
}

var bankIdentifiers = map[string]string{
	"0100": "KOMBCZPPXXX",
	"0300": "CEKOCZPPXXX",
	"0600": "AGBACZPPXXX",
	"0710": "CNBACZPPXXX",
	"0800": "GIBACZPXXXX",
	"2010": "FIOBCZPPXXX",
	"2060": "CITFCZPPXXX",
	"2070": "MPUBCZPPXXX",
	"2220": "ARTTCZPPXXX",
	"2250": "CTASCZ22XXX",
	"2600": "CITICZPXXXX",
	"2700": "BACXCZPPXXX",
	"3030": "AIRACZPPXXX",
	"3060": "BPKOCZPPXXX",
	"3500": "INGBCZPPXXX",
	"4300": "NROZCZPPXXX",
	"5500": "RZBCCZPPXXX",
	"5800": "JTBPCZPPXXX",
	"6000": "PMBPCZPPXXX",
	"6200": "COBACZPXXXX",
	"6210": "BREXCZPPXXX",
	"6300": "GEBACZPPXXX",
	"6363": "PTBNCZPPXXX",
	"6700": "SUBACZPPXXX",
	"6800": "VBOECZ2XXXX",
	"7101": "PNTBCZPPXXX",
	"7910": "DEUTCZPXXXX",
	"8030": "GENOCZ21XXX",
	"8040": "OBKLCZ2XXXX",
	"8090": "CZEECZPPXXX",
	"8150": "MIDLCZPPXXX",
	"8198": "FFCSCZP1XXX",
	"8220": "PAERCZP1XXX",
	"8250": "BKCHCZPPXXX",
	"8255": "COMMCZPPXXX",
	"8265": "ICBKCZPPXXX",
}
