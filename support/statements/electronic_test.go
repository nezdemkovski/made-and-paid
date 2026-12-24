package statements

import (
	"strings"
	"testing"
)

func TestMT940ChecksBalancesAndDatesAcrossNewYear(t *testing.T) {
	const content = `:20:STMT
:25:DE89370400440532013000
:60F:C261231EUR10,00
:61:2612310101RC9,90NTRFREF//1
:62F:C270101EUR0,10`
	a := Destination{"EUR", "DE89 3704 0044 0532 0130 00"}
	lines, err := ParseMT940(content, a)
	if err != nil || len(lines) != 1 || lines[0].Amount.String() != "-9.90" || lines[0].PaidOn.String() != "2027-01-01" || lines[0].PaymentReference != nil {
		t.Fatalf("%v %v", lines, err)
	}
	for _, pair := range [][2]string{{"0,10", "0,11"}, {"EUR", "USD"}, {"0101RC", "0230RC"}, {"9,90", "9,901"}, {"DE89", "DE88"}, {":62F:", ":63:"}} {
		if _, err := ParseMT940(strings.Replace(content, pair[0], pair[1], 1), a); err == nil {
			t.Errorf("accepted %v", pair)
		}
	}
}

func TestCAMTBatchNeverAssignsWholeAmountToFirstRecipient(t *testing.T) {
	const content = `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Acct><Id><IBAN>DE89370400440532013000</IBAN></Id></Acct><Ntry><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>DBIT</CdtDbtInd><Sts><Cd>BOOK</Cd></Sts><BookgDt><DtTm>2026-12-01T22:30:01Z</DtTm></BookgDt><NtryDtls><TxDtls><RmtInf><Ustrd>INV-1</Ustrd></RmtInf></TxDtls><TxDtls><RmtInf><Ustrd>INV-2</Ustrd></RmtInf></TxDtls></NtryDtls></Ntry></Stmt></BkToCstmrStmt></Document>`
	a := Destination{"EUR", "DE89370400440532013000"}
	lines, err := ParseCAMT(content, a)
	if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || lines[0].Amount.String() != "-100.00" {
		t.Fatalf("%v %v", lines, err)
	}
	for _, pair := range [][2]string{{"BOOK", "PDNG"}, {"EUR", "USD"}, {"DE89", "DE88"}, {"053", "054"}, {"100.00", "100.001"}, {"</Document>", "</Document><extra/>"}} {
		if _, err := ParseCAMT(strings.Replace(content, pair[0], pair[1], 1), a); err == nil {
			t.Errorf("accepted %v", pair)
		}
	}
}

func TestCAMTAmbiguousRemittanceCannotFallBackToEndToEndID(t *testing.T) {
	const content = `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Ntry><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><NtryDtls><TxDtls><Refs><EndToEndId>INV-3</EndToEndId></Refs><RmtInf>%s</RmtInf></TxDtls></NtryDtls></Ntry></Stmt></BkToCstmrStmt></Document>`
	for _, remittance := range []string{"<Strd><CdtrRefInf><Ref>INV-1</Ref></CdtrRefInf></Strd><Strd><CdtrRefInf><Ref>INV-2</Ref></CdtrRefInf></Strd>", "<Ustrd>INV-1</Ustrd><Ustrd>INV-2</Ustrd>"} {
		lines, err := ParseCAMT(strings.Replace(content, "%s", remittance, 1), Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || lines[0].Note == nil || !strings.Contains(*lines[0].Note, "INV-1") || !strings.Contains(*lines[0].Note, "INV-2") {
			t.Errorf("%+v %v", lines, err)
		}
	}
}
