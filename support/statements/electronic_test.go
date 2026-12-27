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
	for _, other := range []string{
		strings.Replace(content, "INV-2", "INV-3", 1),
		strings.Replace(content, "<Ustrd>INV-2</Ustrd>", "<Strd><CdtrRefInf><Ref>INV-2</Ref></CdtrRefInf></Strd>", 1),
		strings.Replace(content, "<TxDtls>", "<TxDtls><RltdPties><Cdtr><Pty><Nm>Studio</Nm></Pty></Cdtr></RltdPties>", 1),
	} {
		next, err := ParseCAMT(other, a)
		if err != nil || len(next) != 1 || next[0].ExternalID == lines[0].ExternalID || next[0].PaymentReference != nil {
			t.Errorf("different batch: %+v %v", next, err)
		}
	}
	for _, pair := range [][2]string{{"2026-12-01", "2026-02-31"}, {"BOOK", "PDNG"}, {"EUR", "USD"}, {"DE89", "DE88"}, {"053", "054"}, {"100.00", "100.001"}, {"</Document>", "</Document><extra/>"}} {
		if _, err := ParseCAMT(strings.Replace(content, pair[0], pair[1], 1), a); err == nil {
			t.Errorf("accepted %v", pair)
		}
	}
}

func TestCAMTAmbiguousRemittanceCannotFallBackToEndToEndID(t *testing.T) {
	const content = `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Ntry><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><NtryDtls><TxDtls><Refs><EndToEndId>INV-3</EndToEndId></Refs><RmtInf>%s</RmtInf></TxDtls></NtryDtls></Ntry></Stmt></BkToCstmrStmt></Document>`
	for _, remittance := range []string{"<Strd><CdtrRefInf><Ref>INV-1</Ref></CdtrRefInf></Strd><Ustrd>INV-2</Ustrd>", "<Strd><RfrdDocInf><Nb>INV-1</Nb></RfrdDocInf><RfrdDocInf><Nb>INV-2</Nb></RfrdDocInf></Strd>", "<Strd><AddtlRmtInf>INV-1</AddtlRmtInf></Strd><Ustrd>INV-2</Ustrd>", "<Strd><CdtrRefInf><Ref>INV-1</Ref></CdtrRefInf></Strd><Strd><CdtrRefInf><Ref>INV-2</Ref></CdtrRefInf></Strd>", "<Ustrd>INV-1</Ustrd><Ustrd>INV-2</Ustrd>"} {
		lines, err := ParseCAMT(strings.Replace(content, "%s", remittance, 1), Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || lines[0].Note == nil || !strings.Contains(*lines[0].Note, "INV-1") || !strings.Contains(*lines[0].Note, "INV-2") {
			t.Errorf("%+v %v", lines, err)
		}
	}
}

func TestCAMTSingleDebitUsesCreditorAndUnambiguousReference(t *testing.T) {
	const content = `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Ntry><Amt Ccy="EUR">15</Amt><CdtDbtInd>DBIT</CdtDbtInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><AcctSvcrRef>A</AcctSvcrRef><NtryDtls><TxDtls><Refs><EndToEndId>INV-3</EndToEndId></Refs><RltdPties><Cdtr><Nm>Studio</Nm></Cdtr></RltdPties><RmtInf>%s</RmtInf></TxDtls></NtryDtls></Ntry></Stmt></BkToCstmrStmt></Document>`
	for xml, want := range map[string]string{"<Strd><CdtrRefInf><Ref>INV-1</Ref></CdtrRefInf></Strd>": "INV-1", "<Ustrd>INV-2</Ustrd>": "INV-2", "": "INV-3"} {
		lines, err := ParseCAMT(strings.Replace(content, "%s", xml, 1), Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || strValue(lines[0].PaymentReference) != want || strValue(lines[0].Counterparty) != "Studio" || !strings.HasPrefix(lines[0].ExternalID, "camt:") {
			t.Errorf("%s: %+v %v", xml, lines, err)
		}
	}
	withoutRef := strings.NewReplacer("<AcctSvcrRef>A</AcctSvcrRef>", "", "<Refs>", "<Refs><TxId>TX-A</TxId>", "%s", "").Replace(content)
	a, err := ParseCAMT(withoutRef, Destination{Currency: "EUR"})
	if err != nil || len(a) != 1 {
		t.Fatalf("first transaction: %+v %v", a, err)
	}
	b, err := ParseCAMT(strings.Replace(withoutRef, "TX-A", "TX-B", 1), Destination{Currency: "EUR"})
	if err != nil || len(b) != 1 || a[0].ExternalID == b[0].ExternalID || strValue(b[0].PaymentReference) != "INV-3" {
		t.Fatalf("different transactions with the same reference: %+v %+v %v", a, b, err)
	}
	changed, err := ParseCAMT(strings.Replace(withoutRef, ">15<", ">17<", 1), Destination{Currency: "EUR"})
	if err != nil || len(changed) != 1 || a[0].ExternalID != changed[0].ExternalID {
		t.Fatalf("changed amount hid a conflicting transaction: %+v %v", changed, err)
	}
}

func TestMT940ChecksOverdraftPrecisionAndPriorYearBooking(t *testing.T) {
	const text = `:25:DE89
:60F:D261230EUR1,00
:61:2701021231C2,00NTRFREF//1
:86:Payment
:62F:C270102EUR1,00
-`
	a := Destination{"EUR", "DE89"}
	lines, err := ParseMT940(text, a)
	if !IsMT940(text) || err != nil || len(lines) != 1 || lines[0].PaidOn.String() != "2026-12-31" || strValue(lines[0].Note) != "Payment\nNTRF=\"REF\"" {
		t.Fatalf("%v %v", lines, err)
	}
	for _, pair := range [][2]string{{":25:", ":25:DE89\n:25:"}, {":60F:", ":60F:D261230EUR1,00\n:60F:"}, {"EUR1,00", "EUR1,001"}, {"2701021231", "2702301231"}, {":61:", ":61:bad\n:61:"}, {"D261230EUR1,00", "C270102EUR999999999999,99"}} {
		if _, err := ParseMT940(strings.Replace(text, pair[0], pair[1], 1), a); err != errInvalid {
			t.Errorf("accepted %v", pair)
		}
	}
}

func TestMT940BookedYearComesFromTheStatementPeriod(t *testing.T) {
	const raw = ":25:DE89\n:60F:C270104EUR100,00\n:61:2611300105RC10,00NTRFNONREF//R1\n:62F:C270105EUR90,00"
	lines, err := ParseMT940(raw, Destination{Currency: "EUR"})
	if err != nil || len(lines) != 1 || lines[0].PaidOn.String() != "2027-01-05" {
		t.Fatal(lines, err)
	}
	for _, opening := range []string{"260104", "270106"} {
		if _, err := ParseMT940(strings.Replace(raw, "270104", opening, 1), Destination{Currency: "EUR"}); err != errInvalid {
			t.Errorf("accepted period starting %s", opening)
		}
	}
}
