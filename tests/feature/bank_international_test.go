package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/support/statements"
)

func TestBankStatementUsesIssuerReferenceAndDistinguishesPrefixes(t *testing.T) {
	for _, tc := range []struct{ country, currency, reference, uploaded, other string }{
		{"DE", "EUR", "RF18539007547034", "rf18 5390 0754 7034", "18539007547034"},
		{"US", "USD", "INV-2026-07", "Inv-2026-07", "202607"},
		{"CZ", "CZK", "202407", "2024/07", "202408"},
	} {
		t.Run(tc.country, func(t *testing.T) {
			client, account := ownerClient(t)
			companyIn(t, client, account, tc.country)
			bank := newBankAccount(client, tc.currency)
			buyer := addContact(t, client, map[string]any{"name": "Studio", "country": "DE"})
			makeInvoice := func(reference string) int64 {
				return issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": tc.currency, "payment_reference": reference, "lines": []any{line("Design", "1", "130", "0")}})).ID
			}
			target, other := makeInvoice(tc.reference), makeInvoice(tc.other)
			cols := columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2")
			csv := "Date;Amount;Reference\n2026-12-01;130.00;"
			result := imported(t, client, bank.ID, "statement.csv", csv+tc.uploaded+"\n", cols)
			if result.Paired != 1 {
				t.Fatalf("import: %+v", result)
			}
			client.Get("/invoices/"+itoa(target)).AssertOK().AssertProp("invoice.status", "paid")
			again := imported(t, client, bank.ID, "statement.csv", csv+tc.reference+"\n"+"2026-12-01;130.00;"+tc.other+"\n", cols)
			if again.Duplicates != 1 || again.Paired != 1 {
				t.Fatalf("reimport: %+v", again)
			}
			client.Get("/invoices/"+itoa(other)).AssertOK().AssertProp("invoice.status", "paid")
		})
	}
}

func TestBookedBankStatementsPairOnceAndLeaveSplitsAndReversalsForReview(t *testing.T) {
	for _, tc := range []struct{ format, body string }{
		{"camt.053", `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Acct><Id><IBAN>DE89370400440532013000</IBAN></Id><Ccy>EUR</Ccy></Acct>
 <Ntry><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts><Cd>BOOK</Cd></Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><AcctSvcrRef>A</AcctSvcrRef><NtryDtls><TxDtls><RmtInf><Strd><CdtrRefInf><Ref>INV-42</Ref></CdtrRefInf></Strd></RmtInf></TxDtls></NtryDtls></Ntry>
 <Ntry><Amt Ccy="EUR">35.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><NtryDtls><TxDtls><RmtInf><Ustrd>INV-43</Ustrd></RmtInf></TxDtls></NtryDtls></Ntry>
 <Ntry><Amt Ccy="EUR">65.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><NtryDtls><TxDtls><RmtInf><Ustrd>INV-43</Ustrd></RmtInf></TxDtls></NtryDtls></Ntry>
 <Ntry><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><RvslInd>true</RvslInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><NtryDtls><TxDtls><RmtInf><Ustrd>INV-43</Ustrd></RmtInf></TxDtls></NtryDtls></Ntry>
 <Ntry><Amt Ccy="EUR">2.50</Amt><CdtDbtInd>DBIT</CdtDbtInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt></Ntry>
 </Stmt></BkToCstmrStmt></Document>`},
		{"mt940", `:20:STMT
:25:DE89370400440532013000
:28C:1/1
:60F:C261201EUR0,00
:61:2612011201C100,00NTRFINV-42//A
:61:2612011201C35,00NTRFINV-43//B
:61:2612011201C65,00NTRFINV-43//C
:61:2612011201RD100,00NTRFINV-43//D
:61:2612011201D2,50NCHGNONREF//E
:86:Gebühr
:62F:C261201EUR297,50
-`},
	} {
		t.Run(tc.format, func(t *testing.T) {
			client, account := ownerClient(t)
			companyIn(t, client, account, "DE")
			bank := newBankAccount(client, "EUR")
			buyer := addContact(t, client, map[string]any{"name": "Studio", "country": "DE"})
			for _, ref := range []string{"INV-42", "INV-43"} {
				issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "payment_reference": ref, "lines": []any{line("Design", "1", "100", "0")}}))
			}
			ledger := "/bank/accounts/" + itoa(bank.ID)
			client.From(ledger).Upload(ledger+"/statement-previews", nil, gpcFile("statement.txt", tc.body)).AssertRedirect(ledger).AssertInertia("Bank/Accounts/Show").AssertFlash("statementPreview.format", tc.format).AssertFlash("statementPreview.line_count", 5).AssertFlash("statementPreview.lines.4.amount", "-2.50")
			importStatement(client, bank.ID, "statement.txt", strings.Replace(tc.body, "EUR", "USD", 1), nil).AssertRedirectBackWithErrors("file")
			client.AssertDatabaseCount("bank_statements", 0)
			result := imported(t, client, bank.ID, "statement.txt", tc.body, nil)
			if result.Format != tc.format || result.Imported != 5 || result.Paired != 1 || result.Unpaired != 3 {
				t.Fatalf("import %+v", result)
			}
			again := imported(t, client, bank.ID, "statement.txt", tc.body, nil)
			if again.Duplicates != 5 || again.Imported != 0 {
				t.Fatalf("reimport %+v", again)
			}
		})
	}
}

func TestInternationalCSVRecognizesAnExistingNumericFingerprint(t *testing.T) {
	c, a := ownerClient(t)
	companyIn(t, c, a, "DE")
	bank := newBankAccount(c, "EUR")
	cols := columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2")
	csv := "Date;Amount;Reference\n2026-12-01;130.00;INV-0012\n"
	imported(t, c, bank.ID, "old.csv", csv, cols)
	old, err := statements.CsvLines([][]string{{"2026-12-01", "130.00", "INV-0012"}}, statements.CsvColumns{Date: new(0), Amount: new(1), PaymentReference: new(2)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("bank_movements").WhereEq("bank_account_id", bank.ID).Update(c.Context(), db.Values{"external_id": old[0].ExternalID, "payment_reference": "12"}); err != nil {
		t.Fatal(err)
	}
	result := imported(t, c, bank.ID, "again.csv", csv, cols)
	if result.Duplicates != 1 || result.Imported != 0 {
		t.Fatal(result)
	}
	c.AssertDatabaseCount("bank_movements", 1)
}
