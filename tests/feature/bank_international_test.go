package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/models"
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

func TestInternationalCSVRequiresReviewForLossyHistoricalReferences(t *testing.T) {
	c, a := ownerClient(t)
	companyIn(t, c, a, "DE")
	bank := newBankAccount(c, "EUR")
	cols := columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2")
	csv := "Date;Amount;Reference\n2026-12-01;130.00;INV-0012\n"
	imported(t, c, bank.ID, "old.csv", csv, cols)
	const historicalID = "csv-row:88f94e99880b402808b6b4095afe52e4a573931998869056e45a6cb25c589e2e:1"
	if _, err := db.Table("bank_movements").WhereEq("bank_account_id", bank.ID).Update(c.Context(), db.Values{"external_id": historicalID, "payment_reference": "12"}); err != nil {
		t.Fatal(err)
	}
	other := "2026-12-01;130.00;ORDER-12\n"
	for _, content := range []string{csv, csv + other, "Date;Amount;Reference\n" + other + "2026-12-01;130.00;INV-0012\n"} {
		assertFlashedError(importStatement(c, bank.ID, "again.csv", content, cols).AssertInvalid("file"), "STATEMENT_LEGACY_OVERLAP")
		c.AssertDatabaseCount("bank_movements", 1)
		c.AssertDatabaseCount("bank_statements", 1)
	}
	cols.Set("external_id_column", "3")
	reconciled := "Date;Amount;Reference;ID\n2026-12-01;130.00;ORDER-12;bank-44\n"
	otherID := "2026-12-01;150.00;OTHER-88;bank-44\n"
	for _, content := range []string{reconciled + otherID, "Date;Amount;Reference;ID\n" + otherID + "2026-12-01;130.00;ORDER-12;bank-44\n"} {
		assertFlashedError(importStatement(c, bank.ID, "conflict.csv", content, cols).AssertInvalid("file"), "STATEMENT_ID_CONFLICT")
		c.AssertDatabaseCount("bank_movements", 1)
		c.AssertDatabaseCount("bank_statements", 1)
	}
	if got := imported(t, c, bank.ID, "new.csv", reconciled, cols); got.Imported != 1 {
		t.Fatal(got)
	}
	assertFlashedError(importStatement(c, bank.ID, "changed.csv", "Date;Amount;Reference;ID\n"+otherID, cols).AssertInvalid("file"), "STATEMENT_ID_CONFLICT")
	c.AssertDatabaseCount("bank_statements", 2)
	if got := imported(t, c, bank.ID, "new.csv", reconciled, cols); got.Duplicates != 1 {
		t.Fatal(got)
	}
	c.AssertDatabaseCount("bank_movements", 2)
}

func TestElectronicStatementRejectsConflictingIdentifiersBeforeImport(t *testing.T) {
	const original = `:20:STMT
:25:DE89370400440532013000
:28C:1/1
:60F:C261201EUR0,00
:61:2612011201C10,00NTRFINV-42//A
:61:2612011201C20,00NTRFINV-43//B
:62F:C261201EUR30,00
-`
	c, a := ownerClient(t)
	companyIn(t, c, a, "DE")
	bank := newBankAccount(c, "EUR")
	path := "/bank/accounts/" + itoa(bank.ID)
	reject := func(content string) {
		t.Helper()
		assertFlashedError(c.From(path).Upload(path+"/statement-previews", nil, gpcFile("statement.txt", content)).AssertInvalid("file"), "STATEMENT_ID_CONFLICT")
		assertFlashedError(importStatement(c, bank.ID, "statement.txt", content, nil).AssertInvalid("file"), "STATEMENT_ID_CONFLICT")
	}
	reject(strings.Replace(original, "//B", "//A", 1))
	c.AssertDatabaseCount("bank_movements", 0)
	c.AssertDatabaseCount("bank_statements", 0)
	if result := imported(t, c, bank.ID, "statement.txt", original, nil); result.Imported != 2 {
		t.Fatal(result)
	}
	reject(strings.NewReplacer("//A", "//B", "//B", "//A").Replace(original))
	reject(strings.Replace(original, "INV-43", "INV-44", 1))
	c.AssertDatabaseCount("bank_movements", 2)
	c.AssertDatabaseCount("bank_statements", 1)
}

func TestCAMTBatchIdentityAndReferredInvoicesStayDistinctAcrossUploads(t *testing.T) {
	c, a := ownerClient(t)
	companyIn(t, c, a, "DE")
	bank := newBankAccount(c, "EUR")
	buyer := addContact(t, c, map[string]any{"country": "DE", "name": "Studio"})
	invoice := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "payment_reference": "INV-3", "lines": []any{line("Design", "1", "100", "0")}}))
	const prefix = `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Ntry><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt>`
	const suffix = `</NtryDtls></Ntry></Stmt></BkToCstmrStmt></Document>`
	const batch = `<NtryDtls><TxDtls><RmtInf><Ustrd>INV-1</Ustrd></RmtInf></TxDtls><TxDtls><RmtInf><Ustrd>INV-2</Ustrd></RmtInf></TxDtls>`
	const tagged = `<AcctSvcrRef>A</AcctSvcrRef>` + batch
	const structured = `<NtryDtls><TxDtls><Refs><EndToEndId>INV-3</EndToEndId></Refs><RmtInf><Strd><RfrdDocInf><Nb>INV-1</Nb></RfrdDocInf><RfrdDocInf><Nb>INV-2</Nb></RfrdDocInf></Strd></RmtInf></TxDtls>`
	for _, body := range []string{structured, batch, strings.Replace(batch, "INV-1", "INV-4", 1), tagged} {
		if got := imported(t, c, bank.ID, "statement.xml", prefix+body+suffix, nil); got.Imported != 1 || got.Unpaired != 1 || got.Paired != 0 {
			t.Fatalf("%s: %+v", body, got)
		}
	}
	c.Get("/invoices/"+itoa(invoice.ID)).AssertOK().AssertProp("invoice.paid_amount", "0.00")
	assertFlashedError(importStatement(c, bank.ID, "changed.xml", prefix+strings.Replace(tagged, "INV-1", "INV-5", 1)+suffix, nil).AssertInvalid("file"), "STATEMENT_ID_CONFLICT")
	c.AssertDatabaseCount("bank_statements", 4)
	if got := imported(t, c, bank.ID, "again.xml", prefix+batch+suffix, nil); got.Duplicates != 1 || got.Imported != 0 {
		t.Fatal(got)
	}
	c.AssertDatabaseCount("bank_movements", 4)
}

func TestCAMTSingleTransactionIDsSeparateEqualBookingsAndDetectConflicts(t *testing.T) {
	c, a := ownerClient(t)
	companyIn(t, c, a, "DE")
	bank := newBankAccount(c, "EUR")
	const body = `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Ntry><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><NtryDtls><TxDtls><Refs><TxId>TX-A</TxId><EndToEndId>ORDER</EndToEndId></Refs><RmtInf><Ustrd>Invoice</Ustrd></RmtInf></TxDtls></NtryDtls><AddtlNtryInf>Details</AddtlNtryInf></Ntry></Stmt></BkToCstmrStmt></Document>`
	second := strings.Replace(body, "TX-A", "TX-B", 1)
	for _, input := range []string{body, second} {
		if got := imported(t, c, bank.ID, "statement.xml", input, nil); got.Imported != 1 || got.Duplicates != 0 {
			t.Fatal(got)
		}
	}
	if got := imported(t, c, bank.ID, "repeat.xml", second, nil); got.Duplicates != 1 || got.Imported != 0 {
		t.Fatal(got)
	}
	for _, value := range []string{"ORDER", "Invoice", "Details", "100.00"} {
		changed := strings.Replace(second, value, "101.00", 1)
		assertFlashedError(importStatement(c, bank.ID, "changed.xml", changed, nil).AssertInvalid("file"), "STATEMENT_ID_CONFLICT")
	}
	c.AssertDatabaseCount("bank_movements", 2)
	c.AssertDatabaseCount("bank_statements", 3)
	c.AssertDatabaseHas("bank_movements", db.Values{"payment_reference": "Invoice"})
	third := strings.Replace(body, "TX-A", "TX-C", 1)
	withReference := strings.Replace(third, "<NtryDtls>", "<AcctSvcrRef>TX-A</AcctSvcrRef><NtryDtls>", 1)
	if got := imported(t, c, bank.ID, "referenced.xml", withReference, nil); got.Imported != 1 {
		t.Fatal(got)
	}
	changed := strings.Replace(withReference, "<TxId>TX-C", "<TxId>TX-D", 1)
	assertFlashedError(importStatement(c, bank.ID, "changed.xml", changed, nil).AssertInvalid("file"), "STATEMENT_ID_CONFLICT")
	c.AssertDatabaseCount("bank_movements", 3)
	c.AssertDatabaseCount("bank_statements", 4)
}

func TestStatementIdentitySurvivesSuppressedMatchingReferences(t *testing.T) {
	for _, tc := range []struct{ name, ext, body string }{
		{"structured reversal", "xml", `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Ntry><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>DBIT</CdtDbtInd><RvslInd>true</RvslInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><NtryDtls><TxDtls><RmtInf><Strd><CdtrRefInf><Ref>INV-42</Ref></CdtrRefInf></Strd></RmtInf></TxDtls></NtryDtls></Ntry></Stmt></BkToCstmrStmt></Document>`},
		{"bank reference under details", "xml", `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Ntry><Amt Ccy="EUR">100.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts>BOOK</Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><NtryDtls><TxDtls><Refs><AcctSvcrRef>INV-42</AcctSvcrRef></Refs><RmtInf><Ustrd>Invoice</Ustrd></RmtInf></TxDtls></NtryDtls></Ntry></Stmt></BkToCstmrStmt></Document>`},
		{"MT940 reversal", "sta", `:20:STMT
:25:DE89370400440532013000
:28C:1/1
:60F:C261201EUR0,00
:61:2612011201RD100,00NTRFINV-42
:62F:C261201EUR100,00
-`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, a := ownerClient(t)
			companyIn(t, c, a, "DE")
			bank := newBankAccount(c, "EUR")
			for idx, ref := range []string{"INV-42", "INV-43", "INV-43"} {
				got := imported(t, c, bank.ID, "statement."+tc.ext, strings.Replace(tc.body, "INV-42", ref, 1), nil)
				if got.Imported+got.Duplicates != 1 || (got.Duplicates == 1) != (idx == 2) || got.Paired != 0 {
					t.Fatalf("import %d for %s: %+v", idx, ref, got)
				}
			}
			c.AssertDatabaseCount("bank_movements", 2)
			if strings.Contains(tc.name, "reversal") {
				c.AssertDatabaseMissing("bank_movements", db.Values{"payment_reference": "INV-42"})
			} else {
				changed := strings.Replace(tc.body, "100.00", "101.00", 1)
				assertFlashedError(importStatement(c, bank.ID, "changed.xml", changed, nil).AssertInvalid("file"), "STATEMENT_ID_CONFLICT")
			}
		})
	}
}

func TestCAMTFreeTextCannotJoinTwoNumbersToPayACzechInvoice(t *testing.T) {
	c, a := ownerClient(t)
	companyIn(t, c, a, "CZ")
	bank := newBankAccount(c, "CZK")
	buyer := addContact(t, c, map[string]any{"name": "Studio", "country": "DE"})
	inv := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "CZK", "payment_reference": "1234", "lines": []any{line("Design", "1", "100", "0")}}))
	body := `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt><Stmt><Acct><Id><IBAN>CZ6508000000192000145399</IBAN></Id><Ccy>CZK</Ccy></Acct><Ntry><Amt Ccy="CZK">100.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts><Cd>BOOK</Cd></Sts><BookgDt><Dt>2026-12-01</Dt></BookgDt><AcctSvcrRef>A</AcctSvcrRef><NtryDtls><TxDtls><RmtInf><Ustrd>Invoices 12 and 34</Ustrd></RmtInf></TxDtls></NtryDtls></Ntry></Stmt></BkToCstmrStmt></Document>`
	result := imported(t, c, bank.ID, "statement.xml", body, nil)
	if result.Paired != 0 || result.Unpaired != 1 {
		t.Fatalf("ambiguous payment: %+v", result)
	}
	c.AssertDatabaseEmpty("invoice_payments")
	c.AssertDatabaseHas("bank_movements", db.Values{"payment_reference": "Invoices 12 and 34", "pairing_state": models.PairingUnpaired})
	again := imported(t, c, bank.ID, "statement.xml", body, nil)
	if again.Duplicates != 1 || again.Imported != 0 {
		t.Fatalf("reimport: %+v", again)
	}
	exact := strings.NewReplacer("Invoices 12 and 34", "001234", "<AcctSvcrRef>A", "<AcctSvcrRef>B").Replace(body)
	if got := imported(t, c, bank.ID, "statement.xml", exact, nil); got.Paired != 1 {
		t.Fatalf("exact reference: %+v", got)
	}
	c.Get("/invoices/"+itoa(inv.ID)).AssertOK().AssertProp("invoice.status", "paid")
}
