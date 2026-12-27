package statements

import (
	"strings"
	"testing"
)

const bookedCredit = `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Ntry><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts><Cd>BOOK</Cd></Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><NtryDtls><TxDtls><Refs><TxId>TX-A</TxId></Refs><RltdPties><Dbtr><Pty><Nm>Buyer</Nm></Pty></Dbtr></RltdPties><RmtInf><Ustrd>INV-42</Ustrd></RmtInf></TxDtls></NtryDtls></Ntry></Stmt></BkToCstmrStmt></Document>`

func TestCAMTPartialBatchDoesNotAssignEntryToTheOnlyVisibleTransaction(t *testing.T) {
	for _, prefix := range []string{
		"<Btch><NbOfTxs>2</NbOfTxs></Btch>",
		"<Btch><PmtInfId>PART-A</PmtInfId></Btch></NtryDtls><NtryDtls>",
	} {
		raw := strings.Replace(bookedCredit, "<TxDtls>", prefix+"<TxDtls>", 1)
		var first string
		for _, ref := range []string{"INV-42", "INV-43", "INV-42"} {
			lines, err := ParseCAMT(strings.Replace(raw, "INV-42", ref, 1), Destination{Currency: "EUR"})
			if err != nil || len(lines) != 1 {
				t.Fatalf("%v %v", lines, err)
			}
			line := lines[0]
			if line.PaymentReference != nil || line.Counterparty != nil || !strings.Contains(strValue(line.Note), ref) || !strings.Contains(strValue(line.Note), "TX-A") || !strings.HasPrefix(line.ExternalID, "camt-row:") {
				t.Errorf("partial batch: %+v", line)
			}
			if first == "" {
				first = line.ExternalID
			} else if (line.ExternalID == first) != (ref == "INV-42") {
				t.Errorf("unstable batch identity for %s", ref)
			}
		}
	}
}

func TestCAMTReversalPreservesIdentityWithoutMatching(t *testing.T) {
	raw := strings.Replace(bookedCredit, "<Sts>", "<RvslInd>true</RvslInd><Sts>", 1)
	raw = strings.Replace(raw, "<TxId>TX-A</TxId>", "", 1)
	var previous string
	for _, ref := range []string{"INV-42", "INV-43"} {
		lines, err := ParseCAMT(strings.Replace(raw, "INV-42", ref, 1), Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].Amount.String() != "100.00" || lines[0].PaymentReference != nil || !strings.Contains(strValue(lines[0].Note), ref) || lines[0].ExternalID == previous {
			t.Fatalf("%+v %v", lines, err)
		}
		previous = lines[0].ExternalID
	}
}

func TestMT940ContinuationDistinguishesUnreferencedReversals(t *testing.T) {
	const raw = ":25:DE89\n:60F:C261201EUR0,00\n:61:261201RD100,00NTRFINV-42\n:86:Payment\nDetails A\n:62F:C261201EUR100,00"
	var previous string
	for _, note := range []string{"Details A", "Details B"} {
		lines, err := ParseMT940(strings.Replace(raw, "Details A", note, 1), Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || !strings.Contains(strValue(lines[0].Note), note) || lines[0].ExternalID == previous {
			t.Fatalf("%+v %v", lines, err)
		}
		previous = lines[0].ExternalID
	}
}

func TestMT940RejectsInvalidBalanceDatesAndExcessPrecision(t *testing.T) {
	const raw = ":25:DE89\n:60F:C261201EUR0,00\n:61:261201C100,00NTRFREF\n:62F:C261201EUR100,00"
	for _, bad := range []string{strings.Replace(raw, "C261201", "C261332", 1), strings.Replace(raw, "C100,00", "C100,00000000000000000000000", 1)} {
		if lines, err := ParseMT940(bad, Destination{Currency: "EUR"}); err != errInvalid || lines != nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestCAMTRejectsBrokenDatesAndUnbalancedBookedAmounts(t *testing.T) {
	const balances = `<Bal><Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">10</Amt><CdtDbtInd>DBIT</CdtDbtInd></Bal><Bal><Tp><CdOrPrtry><Cd>CLBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">90</Amt><CdtDbtInd>CRDT</CdtDbtInd></Bal>`
	raw := strings.Replace(bookedCredit, "<Ntry>", balances+"<Ntry>", 1)
	if lines, err := ParseCAMT(raw, Destination{Currency: "EUR"}); err != nil || len(lines) != 1 {
		t.Fatal(lines, err)
	}
	for _, change := range [][2]string{{">90<", ">91<"}, {"2026-12-01", "2026-12-011"}, {"<Dt>2026-12-01</Dt>", "<DtTm>2026-12-01T90:00:00Z</DtTm>"}, {"100.00", "100.00000000000000000000000"}, {"EUR", "USD"}} {
		if lines, err := ParseCAMT(strings.Replace(raw, change[0], change[1], 1), Destination{Currency: "EUR"}); err != errInvalid || lines != nil {
			t.Errorf("accepted %v", change)
		}
	}
}

func TestCAMTConflictingTransactionAmountCannotMatchTheWholeEntry(t *testing.T) {
	for _, detail := range []string{`<Amt Ccy="EUR">40</Amt>`, `<AmtDtls><TxAmt><Amt Ccy="EUR">40</Amt></TxAmt></AmtDtls>`, `<CdtDbtInd>DBIT</CdtDbtInd>`} {
		lines, err := ParseCAMT(strings.Replace(bookedCredit, "<TxDtls>", "<TxDtls>"+detail, 1), Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || lines[0].Counterparty != nil || !strings.Contains(strValue(lines[0].Note), "INV-42") {
			t.Errorf("matched inconsistent detail %s: %+v %v", detail, lines, err)
		}
	}
}

func TestStatementPlaceholdersAreNeverMatchingKeys(t *testing.T) {
	lines, err := ParseCAMT(strings.Replace(bookedCredit, "INV-42", " NOTPROVIDED ", 1), Destination{Currency: "EUR"})
	if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil {
		t.Errorf("%+v %v", lines, err)
	}
	lines, err = ParseMT940(":25:DE89\n:60F:C261201EUR0,00\n:61:261201C100,00NTRFNONREF   //NONREF  \n:62F:C261201EUR100,00", Destination{Currency: "EUR"})
	if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || !strings.HasPrefix(lines[0].ExternalID, "mt940-row:") {
		t.Errorf("%+v %v", lines, err)
	}
}

func TestCAMTForeignTransactionRetainsItsIDWhenMatchingIsSuppressed(t *testing.T) {
	raw := strings.Replace(bookedCredit, "<TxDtls>", `<TxDtls><AmtDtls><TxAmt><Amt Ccy="USD">110</Amt></TxAmt></AmtDtls>`, 1)
	var id string
	for _, amount := range []string{"100.00", "101.00"} {
		lines, err := ParseCAMT(strings.Replace(raw, "100.00", amount, 1), Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || !strings.HasPrefix(lines[0].ExternalID, "camt-tx:") || id != "" && lines[0].ExternalID != id {
			t.Fatalf("%+v %v", lines, err)
		}
		id = lines[0].ExternalID
	}
}

func TestMT940SupplementaryDetailsDistinguishBookingsBeforeField86(t *testing.T) {
	const raw = ":25:DE89\n:60F:C261201EUR0,00\n:61:261201C100,00NTRFNONREF\n12345678/A\n:86:Payment\n:62F:C261201EUR100,00"
	var id string
	for _, info := range []string{"12345678/A", "12345678/B"} {
		lines, err := ParseMT940(strings.Replace(raw, "12345678/A", info, 1), Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || strValue(lines[0].Note) != info+"\nPayment" || lines[0].ExternalID == id {
			t.Fatalf("%+v %v", lines, err)
		}
		id = lines[0].ExternalID
	}
}

func TestMT940ChequeNumberIsNotAnInvoiceReference(t *testing.T) {
	const raw = ":25:DE89\n:60F:C261201EUR0,00\n:61:261201C100,00NCHK12345\n:62F:C261201EUR100,00"
	lines, err := ParseMT940(raw, Destination{Currency: "EUR"})
	if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || !strings.Contains(strValue(lines[0].Note), "12345") {
		t.Fatalf("%+v %v", lines, err)
	}
}

func TestCAMTEntryReferencesSeparateOtherwiseIdenticalBookings(t *testing.T) {
	for _, group := range []string{"", "<Btch><NbOfTxs>2</NbOfTxs></Btch>"} {
		raw := strings.NewReplacer("<Ntry>", "<Ntry><NtryRef>A</NtryRef>", "<NtryDtls>", "<NtryDtls>"+group, "<TxId>TX-A</TxId>", "").Replace(bookedCredit)
		var id string
		for i, body := range []string{raw, strings.Replace(raw, ">A<", ">B<", 1), strings.Replace(raw, "100.00", "101.00", 1)} {
			lines, err := ParseCAMT(body, Destination{Currency: "EUR"})
			if err != nil || len(lines) != 1 {
				t.Fatal(lines, err)
			}
			if i == 0 {
				id = lines[0].ExternalID
			} else if (id == lines[0].ExternalID) != (i == 2) {
				t.Errorf("entry reference ignored: %s", lines[0].ExternalID)
			}
		}
	}
}

func TestCAMTAggregateAmountPreventsMatchingTheOnlyVisibleDetail(t *testing.T) {
	raw := strings.Replace(bookedCredit, "<NtryDtls>", `<AmtDtls><TxAmt><Amt Ccy="USD">110</Amt></TxAmt></AmtDtls><NtryDtls>`, 1)
	lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
	if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || lines[0].Counterparty != nil || !strings.Contains(strValue(lines[0].Note), "INV-42") || !strings.Contains(strValue(lines[0].Note), "USD") {
		t.Fatalf("%+v %v", lines, err)
	}
}

func TestCAMTReturnWithoutReversalFlagCannotPayAnInvoice(t *testing.T) {
	raw := strings.Replace(bookedCredit, "</TxDtls>", "<RtrInf><Rsn><Cd>AC01</Cd></Rsn><AddtlInf>Wrong account</AddtlInf></RtrInf></TxDtls>", 1)
	lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
	if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || !strings.HasPrefix(lines[0].ExternalID, "camt-tx:") {
		t.Fatalf("%+v %v", lines, err)
	}
	for _, part := range []string{"AC01", "Wrong account", "INV-42", "TX-A"} {
		if !strings.Contains(strValue(lines[0].Note), part) {
			t.Errorf("missing %s in %s", part, strValue(lines[0].Note))
		}
	}
}

func TestCAMTAlternativeOriginalAmountsRequireManualReview(t *testing.T) {
	for _, tag := range []string{"InstdAmt", "TxAmt", "CntrValAmt", "AnncdPstngAmt", "PrtryAmt"} {
		raw := strings.Replace(bookedCredit, "<TxDtls>", "<TxDtls><AmtDtls><"+tag+`><Amt Ccy="USD">110</Amt></`+tag+"></AmtDtls>", 1)
		lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || !strings.Contains(strValue(lines[0].Note), "USD") || !strings.HasPrefix(lines[0].ExternalID, "camt-tx:") {
			t.Errorf("%s: %+v %v", tag, lines, err)
		}
	}
}

func TestMT940MissingBookingDateUsesClosingDateBeforeFingerprinting(t *testing.T) {
	const raw = ":25:DE89\n:60F:C261231EUR0,00\n:61:261231C100,00NTRFINV-42\n:62F:C270104EUR100,00"
	var id string
	for _, body := range []string{raw, strings.Replace(raw, "261231C", "2612310104C", 1)} {
		lines, err := ParseMT940(body, Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].PaidOn.String() != "2027-01-04" || id != "" && lines[0].ExternalID != id {
			t.Errorf("%+v %v", lines, err)
			continue
		}
		id = lines[0].ExternalID
	}
}

func TestCAMTSingleItemBatchKeepsTransactionIdentityButCannotMatch(t *testing.T) {
	for _, count := range []string{"1", "001", "2", ""} {
		raw := strings.Replace(bookedCredit, "<NtryDtls>", "<NtryDtls><Btch><NbOfTxs>"+count+"</NbOfTxs></Btch>", 1)
		var id string
		for _, amount := range []string{"100.00", "101.00"} {
			lines, err := ParseCAMT(strings.Replace(raw, "100.00", amount, 1), Destination{Currency: "EUR"})
			if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || lines[0].Counterparty != nil {
				t.Fatalf("%+v %v", lines, err)
			}
			if id != "" && (id == lines[0].ExternalID) != (count == "1" || count == "001") {
				t.Errorf("wrong identity for batch count %q", count)
			}
			id = lines[0].ExternalID
		}
	}
}

func TestCAMTSupplementaryReferencesDistinguishEqualBookings(t *testing.T) {
	for _, tag := range []string{"ClrSysRef", "UETR", "InstrId", "ChqNb", "MndtId"} {
		for _, batch := range []string{"", "<Btch><NbOfTxs>2</NbOfTxs></Btch>"} {
			raw := strings.NewReplacer("<TxId>TX-A</TxId>", "<"+tag+">BANK-A</"+tag+"><EndToEndId>NOTPROVIDED</EndToEndId>", "<NtryDtls>", "<NtryDtls>"+batch, "<Ustrd>INV-42</Ustrd>", "").Replace(bookedCredit)
			var id string
			for _, ref := range []string{"BANK-A", "BANK-B"} {
				lines, err := ParseCAMT(strings.Replace(raw, "BANK-A", ref, 1), Destination{Currency: "EUR"})
				if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || lines[0].ExternalID == id || !strings.Contains(strValue(lines[0].Note), ref) {
					t.Errorf("%s %s: %+v %v", tag, batch, lines, err)
					break
				}
				id = lines[0].ExternalID
			}
		}
	}
}

func TestCAMTBankCodesLimitMatchingToConsistentCreditTransfers(t *testing.T) {
	for _, tc := range []struct {
		family, code string
		match        bool
	}{{"RCDT", "ESCT", true}, {"ICDT", "RRTN", false}, {"RCDT", "RRTN", false}, {"ICDT", "ESCT", false}, {"RCDT", "SALA", false}} {
		bankCode := "<BkTxCd><Domn><Cd>PMNT</Cd><Fmly><Cd>" + tc.family + "</Cd><SubFmlyCd>" + tc.code + "</SubFmlyCd></Fmly></Domn></BkTxCd>"
		for _, before := range []string{"<NtryDtls>", "<RltdPties>"} {
			lines, err := ParseCAMT(strings.Replace(bookedCredit, before, bankCode+before, 1), Destination{Currency: "EUR"})
			if err != nil || len(lines) != 1 || (lines[0].PaymentReference != nil) != tc.match || !strings.HasPrefix(lines[0].ExternalID, "camt-tx:") || !tc.match && !strings.Contains(strValue(lines[0].Note), tc.code) {
				t.Errorf("%v at %s: %+v %v", tc, before, lines, err)
			}
		}
	}
}

func TestCAMTAdditionalAmountsPreventMatchingAtBothLevels(t *testing.T) {
	for _, tag := range []string{"Chrgs", "Intrst", "Tax"} {
		for _, before := range []string{"<NtryDtls>", "<RltdPties>"} {
			raw := strings.Replace(bookedCredit, before, "<"+tag+`><Amt Ccy="EUR">2.00</Amt></`+tag+">"+before, 1)
			lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
			if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || !strings.HasPrefix(lines[0].ExternalID, "camt-tx:") || !strings.Contains(strValue(lines[0].Note), "2.00") {
				t.Errorf("%s at %s: %+v %v", tag, before, lines, err)
			}
		}
	}
}

func TestCAMTReceiptTextDistinguishesOtherwiseIdenticalPurchases(t *testing.T) {
	for _, batch := range []string{"", "<Btch><NbOfTxs>2</NbOfTxs></Btch>"} {
		raw := strings.NewReplacer("<TxId>TX-A</TxId>", "<EndToEndId>NOTPROVIDED</EndToEndId>", "<NtryDtls>", "<NtryDtls>"+batch, "<Ustrd>INV-42</Ustrd>", "").Replace(bookedCredit)
		var id string
		for _, receipt := range []string{"Terminal 210 receipt 17", "Terminal 210 receipt 18"} {
			lines, err := ParseCAMT(strings.Replace(raw, "</TxDtls>", "<AddtlTxInf>"+receipt+"</AddtlTxInf></TxDtls>", 1), Destination{Currency: "EUR"})
			if err != nil || len(lines) != 1 || lines[0].ExternalID == id || !strings.Contains(strValue(lines[0].Note), receipt) {
				t.Fatalf("%+v %v", lines, err)
			}
			id = lines[0].ExternalID
		}
	}
}

func TestCAMTReturnsKeepBothOriginalPartiesWithoutGuessingThePayee(t *testing.T) {
	for _, flag := range []string{"<RvslInd>true</RvslInd>", "<RtrInf><Rsn><Cd>AC01</Cd></Rsn></RtrInf>"} {
		raw := strings.Replace(bookedCredit, "<TxId>TX-A</TxId>", "", 1)
		if strings.HasPrefix(flag, "<RtrInf>") {
			raw = strings.Replace(raw, "</TxDtls>", flag+"</TxDtls>", 1)
		} else {
			raw = strings.Replace(raw, "<Sts>", flag+"<Sts>", 1)
		}
		var id string
		for _, account := range []string{"DE89370400440532013000", "DE12500105170648489890"} {
			parties := "<DbtrAcct><Id><IBAN>DE02120300000000202051</IBAN></Id></DbtrAcct><Cdtr><Pty><Nm>Supplier</Nm></Pty></Cdtr><CdtrAcct><Id><IBAN>" + account + "</IBAN></Id></CdtrAcct>"
			lines, err := ParseCAMT(strings.Replace(raw, "</RltdPties>", parties+"</RltdPties>", 1), Destination{Currency: "EUR"})
			if err != nil || len(lines) != 1 || lines[0].ExternalID == id || lines[0].PaymentReference != nil || lines[0].Counterparty != nil {
				t.Fatalf("%+v %v", lines, err)
			}
			for _, part := range []string{"Buyer", "Supplier", account, "DE02120300000000202051", "INV-42"} {
				if !strings.Contains(strValue(lines[0].Note), part) {
					t.Errorf("missing %s in %s", part, strValue(lines[0].Note))
				}
			}
			id = lines[0].ExternalID
		}
	}
}

func TestCAMTEntryNumbersAreLocalToEachStatement(t *testing.T) {
	id := func(statement, tx string) string {
		t.Helper()
		raw := strings.NewReplacer("<Stmt><Ntry>", "<Stmt><Id>"+statement+"</Id><Ntry><NtryRef>1</NtryRef>", "TX-A", tx).Replace(bookedCredit)
		lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 {
			t.Fatal(lines, err)
		}
		return lines[0].ExternalID
	}
	if id("A", "X") == id("B", "Y") || id("A", "") == id("B", "") || id("A", "X") != id("B", "X") {
		t.Fatal("local entry number overrides transaction or statement identity")
	}
}

func TestCAMTReturnCanReuseOriginalTransferIdentifiers(t *testing.T) {
	for _, ref := range []string{"<UETR>5b8d290f-cbe6-4b6f-8c4e-e86632f426af</UETR>", "<TxId>TX-A</TxId>", "<ClrSysRef>ABC</ClrSysRef>"} {
		raw := strings.Replace(bookedCredit, "<TxId>TX-A</TxId>", ref, 1)
		id := func(body string) string {
			t.Helper()
			lines, err := ParseCAMT(body, Destination{Currency: "EUR"})
			if err != nil || len(lines) != 1 {
				t.Fatal(lines, err)
			}
			return lines[0].ExternalID
		}
		original := id(strings.Replace(raw, "CRDT", "DBIT", 1))
		returns := []string{strings.Replace(raw, "</TxDtls>", "<RtrInf/></TxDtls>", 1), strings.Replace(raw, "<Sts>", "<RvslInd>true</RvslInd><Sts>", 1)}
		for _, code := range []string{"RRTN", "RPCR", "XRTN"} {
			returns = append(returns, strings.Replace(raw, "<NtryDtls>", "<BkTxCd><Domn><Cd>PMNT</Cd><Fmly><Cd>ICDT</Cd><SubFmlyCd>"+code+"</SubFmlyCd></Fmly></Domn></BkTxCd><NtryDtls>", 1))
		}
		for _, returned := range returns {
			if got := id(returned); got == original || got != id(returned) {
				t.Errorf("return identity collision %s", got)
			}
		}
	}
}

func TestOnlyPaymentReferencesCanMatchInvoices(t *testing.T) {
	for _, code := range []string{"<Cd>PUOR</Cd>", "<Prtry>ORDER</Prtry>", "<Cd>SCOR</Cd>"} {
		raw := strings.Replace(bookedCredit, "<Ustrd>INV-42</Ustrd>", "<Strd><CdtrRefInf><Tp><CdOrPrtry>"+code+"</CdOrPrtry></Tp><Ref>2026001</Ref></CdtrRefInf></Strd>", 1)
		lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || (lines[0].PaymentReference != nil) != (code == "<Cd>SCOR</Cd>") || lines[0].PaymentReference == nil && !strings.Contains(strValue(lines[0].Note), "2026001") {
			t.Errorf("%s %+v %v", code, lines, err)
		}
	}
	for _, ref := range []string{"2026001", "EREF", "KREF+"} {
		lines, err := ParseMT940(":25:DE89\n:60F:C261201EUR0,00\n:61:261201C100,00NTRF"+ref+"//BANK42\n:86:Invoice 2026002\n:62F:C261201EUR100,00", Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || !strings.Contains(strValue(lines[0].Note), ref) || !strings.Contains(strValue(lines[0].Note), "2026002") {
			t.Errorf("%s %+v %v", ref, lines, err)
		}
	}
}

func TestMT940DifferentValueDatesSeparateSameDayBookings(t *testing.T) {
	const raw = ":25:DE89\n:60F:C270104EUR0,00\n:61:2612300104C100,00NTRFNONREF\n:62F:C270104EUR100,00"
	var id string
	for _, value := range []string{"261230", "261231"} {
		lines, err := ParseMT940(strings.Replace(raw, "261230", value, 1), Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].PaidOn.String() != "2027-01-04" || lines[0].ExternalID == id {
			t.Fatal(lines, err)
		}
		id = lines[0].ExternalID
	}
}

func TestCAMTDistinctUETRsCanShareASenderTransactionNumber(t *testing.T) {
	var id string
	for _, uetr := range []string{"5b8d290f-cbe6-4b6f-8c4e-e86632f426af", "07ca070a-9977-49de-82ea-83f1a5c10e92"} {
		lines, err := ParseCAMT(strings.Replace(bookedCredit, "</Refs>", "<UETR>"+uetr+"</UETR></Refs>", 1), Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].ExternalID == id {
			t.Fatal(lines, err)
		}
		id = lines[0].ExternalID
	}
}

func TestCAMTSupplierRefundCannotPayASalesInvoice(t *testing.T) {
	raw := strings.Replace(bookedCredit, "<RmtInf>", "<Purp><Cd>REFU</Cd></Purp><RmtInf>", 1)
	lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
	if err != nil || len(lines) != 1 || lines[0].PaymentReference != nil || !strings.Contains(strValue(lines[0].Note), "REFU") || !strings.Contains(strValue(lines[0].Note), "INV-42") || !strings.HasPrefix(lines[0].ExternalID, "camt-tx:") {
		t.Fatal(lines, err)
	}
}

func TestCAMTSenderBanksCanReuseTransactionNumbers(t *testing.T) {
	var first string
	for i, bic := range []string{"DEUTDEFF", "COBADEFF", "DEUTDEFF"} {
		raw := strings.Replace(bookedCredit, "<RmtInf>", "<RltdAgts><DbtrAgt><FinInstnId><BICFI>"+bic+"</BICFI></FinInstnId></DbtrAgt></RltdAgts><RmtInf>", 1)
		lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 {
			t.Fatal(lines, err)
		}
		if i == 0 {
			first = lines[0].ExternalID
		} else if (first == lines[0].ExternalID) != (i == 2) {
			t.Fatal(bic, lines)
		}
	}
}

func TestCAMTLocalAccountsSeparateUnreferencedBookings(t *testing.T) {
	for _, tag := range []string{"DbtrAcct", "CdtrAcct"} {
		for _, flag := range []string{"", "<RvslInd>true</RvslInd>"} {
			var first string
			for _, account := range []string{"123", "456"} {
				raw := strings.NewReplacer("<TxId>TX-A</TxId>", "", "<Sts>", flag+"<Sts>", "</RltdPties>", "<"+tag+"><Id><Othr><Id>"+account+"</Id></Othr></Id></"+tag+"></RltdPties>").Replace(bookedCredit)
				if tag == "CdtrAcct" {
					raw = strings.Replace(raw, "CRDT", "DBIT", 1)
				}
				lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
				if err != nil || len(lines) != 1 || lines[0].ExternalID == first || !strings.Contains(strValue(lines[0].Note), account) {
					t.Fatal(lines, err)
				}
				first = lines[0].ExternalID
			}
		}
	}
}

func TestCAMTPaymentFactoryKeepsUltimateParties(t *testing.T) {
	for _, tag := range []string{"UltmtDbtr", "UltmtCdtr"} {
		var first string
		for _, party := range []string{"Subsidiary A", "Subsidiary B"} {
			raw := strings.NewReplacer("<TxId>TX-A</TxId>", "", "</RltdPties>", "<"+tag+"><Pty><Nm>"+party+"</Nm></Pty></"+tag+"></RltdPties>").Replace(bookedCredit)
			lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
			if err != nil || len(lines) != 1 || lines[0].ExternalID == first || !strings.Contains(strValue(lines[0].Note), party) {
				t.Fatal(lines, err)
			}
			first = lines[0].ExternalID
		}
	}
}

func TestCAMTDocumentNumbersRepeatAcrossYears(t *testing.T) {
	var first string
	for _, day := range []string{"2025-01-01", "2026-01-01"} {
		raw := strings.NewReplacer("<TxId>TX-A</TxId>", "", "<Ustrd>INV-42</Ustrd>", "<Strd><RfrdDocInf><Nb>42</Nb><RltdDt>"+day+"</RltdDt></RfrdDocInf></Strd>").Replace(bookedCredit)
		lines, err := ParseCAMT(raw, Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || lines[0].ExternalID == first || !strings.Contains(strValue(lines[0].Note), day) {
			t.Fatal(lines, err)
		}
		first = lines[0].ExternalID
	}
}

func TestCAMTSeparateChargesCanShareTransferUETR(t *testing.T) {
	raw := strings.NewReplacer("CRDT", "DBIT", "</Refs>", "<UETR>07ca070a-9977-49de-82ea-83f1a5c10e92</UETR></Refs>").Replace(bookedCredit)
	seen := map[string]bool{}
	for _, tx := range []string{"TX-A", "FEE-A", "FEE-B"} {
		body := raw
		if tx != "TX-A" {
			body = strings.NewReplacer("TX-A", tx, "100.00", "20.00", "<NtryDtls>", "<BkTxCd><Domn><Cd>PMNT</Cd><Fmly><Cd>ICDT</Cd><SubFmlyCd>CHRG</SubFmlyCd></Fmly></Domn></BkTxCd><NtryDtls>").Replace(raw)
		}
		lines, err := ParseCAMT(body, Destination{Currency: "EUR"})
		if err != nil || len(lines) != 1 || seen[lines[0].ExternalID] || tx != "TX-A" && lines[0].PaymentReference != nil {
			t.Fatal(lines, err)
		}
		seen[lines[0].ExternalID] = true
	}
}

func TestCAMTSupplementaryTransactionIDsSurviveAmountCorrections(t *testing.T) {
	for _, tag := range []string{"AcctSvcrTxId", "AcctOwnrTxId", "MktInfrstrctrTxId"} {
		for _, purpose := range []string{"", "<Purp><Cd>REFU</Cd></Purp>"} {
			raw := strings.NewReplacer("TxId", tag, "<RmtInf>", purpose+"<RmtInf>").Replace(bookedCredit)
			var first string
			for _, amount := range []string{"100.00", "105.00"} {
				lines, err := ParseCAMT(strings.Replace(raw, "100.00", amount, 1), Destination{Currency: "EUR"})
				if err != nil || len(lines) != 1 || first != "" && lines[0].ExternalID != first {
					t.Fatal(tag, lines, err)
				}
				first = lines[0].ExternalID
			}
		}
	}
}
