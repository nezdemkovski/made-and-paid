package feature_test

import (
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

type gpcLine struct {
	amount float64
	vs     string
	name   string
}

type statementResult struct {
	Format     string `json:"format"`
	Imported   int    `json:"imported"`
	Duplicates int    `json:"duplicates"`
	Paired     int    `json:"paired"`
	Unpaired   int    `json:"unpaired"`
}

const statementDay = "011226"

func gpc(lines ...gpcLine) string {
	pad := func(v any, n int) string { s := fmt.Sprint(v); return strings.Repeat("0", max(0, n-len(s))) + s }
	right := func(s string, n int) string { return (s + strings.Repeat(" ", n))[:n] }
	out := []string{"074" + pad("2000145399", 16) + right("Moje firma", 20) + statementDay + strings.Repeat("0", 14) + "+" +
		strings.Repeat("0", 14) + "+" + strings.Repeat("0", 14) + "0" + strings.Repeat("0", 14) + "0001" + statementDay}
	for i, l := range lines {
		code := "2"
		if l.amount < 0 {
			code = "1"
		}
		out = append(out, "075"+pad("2000145399", 16)+pad("190000123457", 16)+pad(4711+i, 13)+
			pad(int64(math.Round(math.Abs(l.amount)*100)), 12)+code+pad(l.vs, 10)+"00"+"0800"+"0308"+pad("0", 10)+
			statementDay+right(l.name, 20)+"0"+"0203"+statementDay)
	}
	return strings.Join(out, "\r\n")
}

func gpcFile(name, content string) webtest.File {
	return webtest.File{Field: "file", Name: name, Content: []byte(content)}
}

func importStatement(client *laraveltest.Client, accountID int64, name, content string, columns url.Values) *webtest.Response {
	return client.From("/bank/accounts/"+itoa(accountID)).Upload("/bank/accounts/"+itoa(accountID)+"/statements", columns, gpcFile(name, content))
}

func imported(t *testing.T, client *laraveltest.Client, accountID int64, name, content string, columns url.Values) statementResult {
	t.Helper()
	return importStatement(client, accountID, name, content, columns).AssertRedirect("/bank/accounts/"+itoa(accountID)).
		AssertInertia("Bank/Accounts/Show").AssertFlash("toast.code", "STATEMENT_IMPORTED").Flash[statementResult]("toast.params")
}

func columns(pairs ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(pairs); i += 2 {
		v.Set(pairs[i], pairs[i+1])
	}
	return v
}

func unpairedOf(client *laraveltest.Client, direction string) []movementView {
	return client.Get("/bank/unpaired?direction="+direction).AssertOK().AssertInertia("Bank/Unpaired/Index").
		AssertProp("filters.direction", direction).Prop[[]movementView]("movements")
}

func pairingCandidates(client *laraveltest.Client, path, q string) *webtest.Response {
	return client.Get(path + "?q=" + url.QueryEscape(q)).AssertOK().AssertPropMissing("candidates").ReloadOnly("candidates")
}

func onMovement(t *testing.T, client *laraveltest.Client, path, action string, body any, code string) *webtest.Response {
	t.Helper()
	return submit(t, client, http.MethodPost, path+action, body).AssertRedirect(path).AssertInertia("Bank/Movements/Show").AssertFlash("toast.code", code)
}

func TestAGpcStatementPairsInvoicesByPaymentReferenceAndAmount(t *testing.T) {
	client, _ := ownerClient(t)
	account := newBankAccount(client, "CZK")
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Vývoj", "1", "1210", "0")}}))

	result := imported(t, client, account.ID, "vypis.gpc", gpc(
		gpcLine{amount: 1210, vs: *inv.PaymentReference, name: "Klient"},
		gpcLine{amount: 500, vs: "9876543", name: "Neznámý"},
		gpcLine{amount: -300, vs: "123", name: "Dodavatel"},
	), nil)
	if result.Format != "gpc" || result.Imported != 3 || result.Duplicates != 0 || result.Paired != 1 || result.Unpaired != 1 {
		t.Fatalf("result: %+v", result)
	}
	invoicePage(client, inv.ID).AssertProp("invoice.status", "paid").AssertProp("invoice.paid_on", "2026-12-01").
		AssertProp("invoice.payments.0.bank_account_id", account.ID).AssertProp("invoice.payments.0.payment_reference", *inv.PaymentReference)
	client.AssertDatabaseCount("bank_movements", 3)
	client.AssertDatabaseCount("invoice_payments", 1)

	ledger := ledgerOf(client, account.ID)
	if ledger.Account.Balance != "1410.00" {
		t.Fatalf("balance: %s", ledger.Account.Balance)
	}
	var paired movementView
	for _, m := range ledger.Movements {
		if m.Amount == "1210.00" {
			paired = m
		}
	}
	if paired.PairingState != "paired" || paired.Unpaired || paired.Document == nil || paired.Document.Number != *inv.Number || *paired.ContactName != buyer.Name {
		t.Fatalf("paired movement: %+v", paired)
	}
	incoming := unpairedOf(client, "incoming")
	if len(incoming) != 1 || incoming[0].Amount != "500.00" || *incoming[0].PaymentReference != "9876543" {
		t.Fatalf("unpaired: %+v", incoming)
	}
	if out := unpairedOf(client, "outgoing"); len(out) != 0 {
		t.Fatalf("outgoing pairing is off, yet: %+v", out)
	}
	client.AssertDatabaseHas("bank_statements", map[string]any{"bank_account_id": account.ID, "file_name": "vypis.gpc", "imported": 3, "paired": 1, "unpaired": 1})
}

func TestLinesImportedBeforeAreSkipped(t *testing.T) {
	client, _ := ownerClient(t)
	account := newBankAccount(client, "CZK")
	file := gpc(gpcLine{amount: 42, vs: "1", name: "Někdo"}, gpcLine{amount: 43, vs: "2", name: "Někdo"})

	imported(t, client, account.ID, "a.gpc", file, nil)
	again := imported(t, client, account.ID, "a.gpc", file, nil)
	if again.Imported != 0 || again.Duplicates != 2 || again.Unpaired != 0 {
		t.Fatalf("again: %+v", again)
	}
	other := newBankAccount(client, "CZK")
	if got := imported(t, client, other.ID, "a.gpc", file, nil); got.Imported != 2 {
		t.Fatalf("another account's statement: %+v", got)
	}
}

func TestHalerAdjustmentPairsPaymentsWithinOneNinetyNine(t *testing.T) {
	client, _ := ownerClient(t)
	account := newBankAccount(client, "CZK")
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Vývoj", "1", "193.60", "0")}}))
	csv := "Datum;Částka;VS\n2026-12-01;192,00;" + *inv.PaymentReference + "\n"
	mapping := columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2")

	if off := imported(t, client, account.ID, "off.csv", csv, mapping); off.Format != "csv" || off.Paired != 0 || off.Unpaired != 1 {
		t.Fatalf("without the adjustment: %+v", off)
	}
	onLedger(t, client, http.MethodPatch, account.ID, "", map[string]any{"payment_adjustment": true}, "LEDGER_ACCOUNT_SAVED")
	if far := imported(t, client, account.ID, "far.csv", strings.Replace(csv, "192,00", "191,60", 1), mapping); far.Paired != 0 {
		t.Fatalf("2,00 Kč off was paired: %+v", far)
	}
	if on := imported(t, client, account.ID, "on.csv", strings.Replace(csv, "192,00", "192,01", 1), mapping); on.Paired != 1 {
		t.Fatalf("with the adjustment: %+v", on)
	}
	invoicePage(client, inv.ID).AssertProp("invoice.status", "paid").AssertProp("invoice.paid_amount", "192.01")
	over := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Vývoj", "1", "100", "0")}}))
	if more := imported(t, client, account.ID, "over.csv", "Datum;Částka;VS\n2026-12-02;101,99;"+*over.PaymentReference+"\n", mapping); more.Paired != 1 {
		t.Fatalf("overpayment: %+v", more)
	}
	invoicePage(client, over.ID).AssertProp("invoice.status", "paid").AssertProp("invoice.paid_amount", "101.99")
}

func TestPaymentAdjustmentNeedsTheIssuersCountryAndCurrency(t *testing.T) {
	for _, tc := range []struct{ country, currency, rate string }{{"CZ", "EUR", "25"}, {"DE", "EUR", "1"}, {"US", "USD", "1"}} {
		t.Run(tc.country+"/"+tc.currency, func(t *testing.T) {
			client, company := ownerClient(t)
			companyIn(t, client, company, tc.country)
			account := newBankAccount(client, tc.currency)
			buyer := addContact(t, client, map[string]any{"name": "Payer", "country": "CZ"})
			inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": tc.currency, "exchange_rate": tc.rate, "payment_reference": "202407", "lines": []any{line("Design", "1", "100", "0")}}))
			path := "/bank/accounts/" + itoa(account.ID)

			assertFlashedError(submit(t, client.From(path), http.MethodPatch, path, map[string]any{"payment_adjustment": true}), "PAYMENT_ADJUSTMENT_UNAVAILABLE")
			client.AssertDatabaseHas("bank_accounts", db.Values{"id": account.ID, "payment_adjustment": false})
			if _, err := db.Table("bank_accounts").WhereEq("id", account.ID).Update(client.Context(), db.Values{"payment_adjustment": true}); err != nil {
				t.Fatal(err)
			}
			result := imported(t, client, account.ID, "near.csv", "Date;Amount;Reference\n2026-12-01;98.01;202407\n", columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2"))
			if result.Paired != 0 || result.Unpaired != 1 {
				t.Fatalf("a payment 1.99 short was paired: %+v", result)
			}
			invoicePage(client, inv.ID).AssertProp("invoice.paid_amount", "0.00").AssertPropCount("invoice.payments", 0)
			movements := unpairedOf(client, "incoming")
			candidates := pairingCandidates(client, "/bank/movements/"+itoa(movements[0].ID), "")
			candidates.AssertProp("candidates.0.id", inv.ID).AssertProp("candidates.0.exact", false)
		})
	}
}

func TestOutgoingPaymentsPairWithExpensesWhenEnabled(t *testing.T) {
	client, _ := ownerClient(t)
	account := newBankAccount(client, "CZK")
	onLedger(t, client, http.MethodPatch, account.ID, "", map[string]any{"expense_pairing": true}, "LEDGER_ACCOUNT_SAVED")
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"payment_reference": "0064077", "lines": []any{line("Nájem", "1", "640", "0")}}))

	if result := imported(t, client, account.ID, "out.gpc", gpc(gpcLine{amount: -640, vs: "64077", name: "Dodavatel"}), nil); result.Paired != 1 {
		t.Fatalf("result: %+v", result)
	}
	expensePage(client, e.ID).AssertProp("expense.status", "paid").AssertPropCount("expense.payments", 1).
		AssertProp("expense.payments.0.amount", "640.00").AssertProp("expense.payments.0.bank_account_id", account.ID)
	client.AssertDatabaseCount("bank_movements", 1)
}

func TestTwoOpenInvoicesWithTheSameSymbolAndAmountAreLeftToTheUser(t *testing.T) {
	client, _ := ownerClient(t)
	account := newBankAccount(client, "CZK")
	buyer := asseco(t, client)
	form := invoiceForm(buyer.ID, map[string]any{"payment_reference": "777", "lines": []any{line("Vývoj", "1", "100", "0")}})
	first, second := issue(t, client, form), issue(t, client, form)

	if result := imported(t, client, account.ID, "a.gpc", gpc(gpcLine{amount: 100, vs: "777", name: "Klient"}), nil); result.Unpaired != 1 {
		t.Fatalf("result: %+v", result)
	}
	invoicePage(client, first.ID).AssertProp("invoice.status", "open")
	invoicePage(client, second.ID).AssertProp("invoice.status", "open")
}

func TestStatementsAreReadBeforeTheImport(t *testing.T) {
	client, _ := ownerClient(t)
	account := newBankAccount(client, "CZK")
	ledger := "/bank/accounts/" + itoa(account.ID)
	preview := func(name, content string) *webtest.Response {
		return client.From(ledger).Upload(ledger+"/statement-previews", nil, gpcFile(name, content))
	}

	preview("a.gpc", gpc(gpcLine{amount: 1210.5, vs: "2026001", name: "Klient s.r.o."}, gpcLine{amount: -99, vs: "0", name: "Banka"})).
		AssertRedirect(ledger).AssertInertia("Bank/Accounts/Show").
		AssertFlash("statementPreview.format", "gpc").AssertFlash("statementPreview.line_count", 2).AssertFlash("statementPreview.lines.0.amount", "1210.50").
		AssertFlash("statementPreview.lines.0.counterparty_account", "19-123457/0800").AssertFlash("statementPreview.lines.1.payment_reference", nil).
		AssertFlash("statementPreview.headers", []any{})
	csv := "Datum;Objem;Variabilní symbol;Název protiúčtu;Zpráva\n01.12.2026;\"1 500,00\";123;Firma s.r.o.;Platba\n"
	preview("a.csv", csv).AssertRedirect(ledger).
		AssertFlash("statementPreview.format", "csv").AssertFlash("statementPreview.line_count", 1).AssertFlash("statementPreview.headers.1", "Objem").
		AssertFlash("statementPreview.rows.0.1", "1 500,00").
		AssertFlash("statementPreview.columns.date_column", 0).AssertFlash("statementPreview.columns.amount_column", 1).
		AssertFlash("statementPreview.columns.payment_reference_column", 2).AssertFlash("statementPreview.columns.counterparty_column", 3).
		AssertFlash("statementPreview.columns.note_column", 4)
	preview("empty.csv", "\n\n").AssertRedirectBackWithErrors("file")

	importStatement(client, account.ID, "a.csv", csv, nil).AssertRedirectBackWithErrors("date_column", "amount_column")
	importStatement(client, account.ID, "a.csv", csv, columns("date_column", "0")).AssertRedirectBackWithErrors("amount_column")
	importStatement(client, account.ID, "a.csv", csv, columns("date_column", "-1", "amount_column", "1")).AssertRedirectBackWithErrors("date_column")
	importStatement(client, account.ID, "a.csv", "Datum;Objem\nzítra;5\n", columns("date_column", "0", "amount_column", "1")).
		AssertRedirectBackWithErrors("file")
	got := imported(t, client, account.ID, "a.csv", csv, columns("date_column", "0", "amount_column", "1", "note_column", "4", "counterparty_column", "3"))
	if got.Imported != 1 || got.Unpaired != 1 {
		t.Fatalf("csv import: %+v", got)
	}
	client.From(ledger).Upload(ledger+"/statements", nil).AssertRedirectBackWithErrors("file")
	client.AssertDatabaseCount("bank_statements", 1)

	cash := cashRegister(t, client)
	assertFlashedError(importStatement(client, cash.ID, "a.gpc", gpc(gpcLine{amount: 1, vs: "1"}), nil), "NOT_A_BANK_ACCOUNT")
}

func TestAnUnpairedPaymentIsPairedByHandOrDismissed(t *testing.T) {
	client, _ := ownerClient(t)
	account := newBankAccount(client, "CZK")
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"payment_reference": "4242", "lines": []any{line("Vývoj", "1", "800", "0")}}))
	near := issue(t, client, invoiceForm(buyer.ID, map[string]any{"payment_reference": "1111", "lines": []any{line("Vývoj", "1", "790", "0")}}))
	euro := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "25", "lines": []any{line("Vývoj", "1", "800", "0")}}))
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"draft": true, "lines": []any{line("Vývoj", "1", "800", "0")}}))
	onLedger(t, client, http.MethodPatch, account.ID, "", map[string]any{"pairing": false}, "LEDGER_ACCOUNT_SAVED")
	imported(t, client, account.ID, "a.gpc", gpc(gpcLine{amount: 800, vs: "4242", name: "Plátce"}, gpcLine{amount: 50, vs: "1", name: "Dar"}), nil)
	onLedger(t, client, http.MethodPatch, account.ID, "", map[string]any{"pairing": true}, "LEDGER_ACCOUNT_SAVED")
	if got := unpairedOf(client, "incoming"); len(got) != 0 {
		t.Fatalf("pairing was off, yet unpaired: %+v", got)
	}

	imported(t, client, account.ID, "b.gpc", gpc(gpcLine{amount: 801, vs: "4242", name: "Plátce"}, gpcLine{amount: 51, vs: "9", name: "Dar"}), nil)
	list := unpairedOf(client, "incoming")
	if len(list) != 2 {
		t.Fatalf("unpaired: %+v", list)
	}
	payment, gift := list[0], list[1]
	if payment.Amount != "801.00" {
		payment, gift = gift, payment
	}
	path := "/bank/movements/" + itoa(payment.ID)

	candidates := pairingCandidates(client, path, "").Prop[[]struct {
		ID    int64  `json:"id"`
		Type  string `json:"type"`
		Exact bool   `json:"exact"`
	}]("candidates")
	if len(candidates) != 2 || candidates[0].ID != inv.ID || candidates[0].Type != "invoice" || candidates[0].Exact || candidates[1].ID != near.ID {
		t.Fatalf("candidates: %+v", candidates)
	}
	pairingCandidates(client, path, "1111").AssertProp("candidates.0.id", near.ID).AssertPropCount("candidates", 1)
	onLedger(t, client, http.MethodPatch, account.ID, "", map[string]any{"payment_adjustment": true}, "LEDGER_ACCOUNT_SAVED")
	pairingCandidates(client, path, "").AssertProp("candidates.0.id", inv.ID).AssertProp("candidates.0.exact", true).AssertProp("candidates.1.exact", false)
	onLedger(t, client, http.MethodPatch, account.ID, "", map[string]any{"payment_adjustment": false}, "LEDGER_ACCOUNT_SAVED")

	from := client.From(path)
	submit(t, from, http.MethodPost, path+"/pairing", nil).AssertRedirectBackWithErrors("invoice_id")
	assertFlashedError(submit(t, from, http.MethodPost, path+"/pairing", map[string]any{"invoice_id": euro.ID}), "PAIR_CURRENCY")
	alien := stranger(client)
	alienBuyer := asseco(t, alien)
	alienInvoice := issue(t, alien, invoiceForm(alienBuyer.ID, nil))
	assertErrorPage(submit(t, client, http.MethodPost, path+"/pairing", map[string]any{"invoice_id": alienInvoice.ID}), http.StatusNotFound)

	onMovement(t, client, path, "/pairing", map[string]any{"invoice_id": inv.ID}, "MOVEMENT_PAIRED").
		AssertProp("movement.pairing_state", "paired").AssertProp("movement.unpaired", false).AssertProp("movement.document.number", *inv.Number)
	invoicePage(client, inv.ID).AssertProp("invoice.status", "paid").AssertProp("invoice.paid_amount", "801.00")
	assertFlashedError(submit(t, from, http.MethodPost, path+"/pairing", map[string]any{"invoice_id": inv.ID}), "MOVEMENT_RESOLVED")
	pairingCandidates(client, path, "").AssertProp("candidates.error.code", "MOVEMENT_RESOLVED")

	payments := invoicePage(client, inv.ID).Prop[paymentsView]("invoice")
	if len(payments.Payments) != 1 {
		t.Fatalf("payments: %+v", payments)
	}
	onInvoice(t, client, http.MethodDelete, inv.ID, "/payments/"+itoa(payments.Payments[0].ID), nil)
	movementPage(client, payment.ID).AssertProp("movement.unpaired", true).AssertProp("movement.document", nil)
	client.AssertDatabaseCount("bank_movements", 4)

	onMovement(t, client, "/bank/movements/"+itoa(gift.ID), "/dismissal", nil, "MOVEMENT_DISMISSED").
		AssertProp("movement.pairing_state", "dismissed").AssertProp("movement.unpaired", false)
	if got := unpairedOf(client, "incoming"); len(got) != 1 || got[0].ID != payment.ID {
		t.Fatalf("after dismissing: %+v", got)
	}
}

func TestAnOutgoingPaymentIsPairedWithAnExpenseByHand(t *testing.T) {
	client, _ := ownerClient(t)
	account := newBankAccount(client, "CZK")
	onLedger(t, client, http.MethodPatch, account.ID, "", map[string]any{"expense_pairing": true}, "LEDGER_ACCOUNT_SAVED")
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"original_number": "FA-2026-7", "lines": []any{line("Nájem", "1", "640", "0")}}))
	imported(t, client, account.ID, "a.gpc", gpc(gpcLine{amount: -600, vs: "5", name: "Dodavatel"}), nil)
	m := unpairedOf(client, "outgoing")[0]
	path := "/bank/movements/" + itoa(m.ID)

	pairingCandidates(client, path, "FA-2026").AssertPropCount("candidates", 1).AssertProp("candidates.0.type", "expense").
		AssertProp("candidates.0.counterparty", supplier.Name).AssertProp("candidates.0.remaining", "640.00")
	sale := issue(t, client, invoiceForm(supplier.ID, nil))
	submit(t, client.From(path), http.MethodPost, path+"/pairing", map[string]any{"invoice_id": sale.ID}).AssertRedirectBackWithErrors("expense_id")
	onMovement(t, client, path, "/pairing", map[string]any{"expense_id": e.ID}, "MOVEMENT_PAIRED").AssertProp("movement.document.type", "expense")
	expensePage(client, e.ID).AssertProp("expense.status", "open").AssertProp("expense.remaining", "40.00")
}

func TestStatementAmountsKeepTheirIdentityAcrossNumberFormats(t *testing.T) {
	client, _ := ownerClient(t)
	bank := newBankAccount(client, "CZK")
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"payment_reference": "99", "lines": []any{line("Fee", "1", "1234.50", "0")}}))
	mapping := columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2")
	file := "Datum;Amount;VS\n2026-12-01;1234.50;99\n2026-12-01;1234.50;99\n"
	first := imported(t, client, bank.ID, "first.csv", file, mapping)
	if first.Imported != 2 || first.Paired != 1 {
		t.Fatalf("first statement: %+v", first)
	}
	for _, amount := range []string{"1234.50", "1234.5", "1 234,50"} {
		again := imported(t, client, bank.ID, "second.csv", strings.ReplaceAll(file, "1234.50", amount), mapping)
		if again.Imported != 0 || again.Duplicates != 2 || again.Paired != 0 {
			t.Errorf("reimport %s: %+v", amount, again)
		}
	}
	client.AssertDatabaseCount("bank_movements", 2)
	client.AssertDatabaseCount("invoice_payments", 1)
	invoicePage(client, inv.ID).AssertProp("invoice.paid_amount", "1234.50")
}

func TestMalformedStatementQuotesRejectTheWholeFile(t *testing.T) {
	client, _ := ownerClient(t)
	bank := newBankAccount(client, "CZK")
	path := "/bank/accounts/" + itoa(bank.ID)
	file := "Date;Amount;Note\n2026-12-01;123;ok\n2026-12-02;456;\"not closed\n"
	client.From(path).Upload(path+"/statement-previews", nil, gpcFile("broken.csv", file)).AssertRedirectBackWithErrors("file")
	importStatement(client, bank.ID, "broken.csv", file, columns("date_column", "0", "amount_column", "1")).AssertRedirectBackWithErrors("file")
	client.AssertDatabaseCount("bank_movements", 0)
	client.AssertDatabaseCount("bank_statements", 0)
}

func TestAStatementImportedDuringAnExchangeRateOutageWritesNothingAndCanBeImportedAgain(t *testing.T) {
	const fixing = "https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/daily.txt?date=07.10.2024"
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	bank := newBankAccount(client, "EUR")
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"currency": "EUR", "exchange_rate": "25.03", "issued_on": "2024-10-07", "payment_reference": "202407", "lines": []any{line("Fee", "1", "146.07", "0")}}))
	file := "Date;Amount;Reference\n2024-10-07;146.07;202407\n2024-10-07;-20.00;\n"
	mapping := columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2")

	table := httpclienttest.Text("07 Oct 2024 #194\nCountry|Currency|Amount|Code|Rate\nEMU|euro|1|EUR|25.345\n")
	fx := httpclienttest.New(client).Respond(fixing, httpclienttest.NewSequence(httpclienttest.FailedConnection()).WhenEmpty(table)).PreventStrayRequests()
	assertFlashedError(importStatement(client, bank.ID, "october.csv", file, mapping), "EXCHANGE_RATE_UNAVAILABLE")
	client.AssertDatabaseCount("bank_statements", 0)
	client.AssertDatabaseCount("bank_movements", 0)
	client.AssertDatabaseCount("invoice_payments", 0)
	invoicePage(client, inv.ID).AssertProp("invoice.status", "open").AssertProp("invoice.paid_amount", "0.00")

	fx.AssertSentCount(1)
	if result := imported(t, client, bank.ID, "october.csv", file, mapping); result.Imported != 2 || result.Paired != 1 {
		t.Fatalf("retry: %+v", result)
	}
	client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "local_amount": "3702.14"})
	if again := imported(t, client, bank.ID, "october.csv", file, mapping); again.Imported != 0 || again.Duplicates != 2 || again.Paired != 0 {
		t.Fatalf("second retry: %+v", again)
	}
	client.AssertDatabaseCount("invoice_payments", 1)
	invoicePage(client, inv.ID).AssertProp("invoice.status", "paid")
}

func TestForeignCompanyPairsAnExplicitPaymentReference(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	bank := newBankAccount(client, "EUR")
	buyer := addContact(t, client, map[string]any{"name": "Studio", "country": "DE"})
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "payment_reference": "123456", "lines": []any{line("Design", "1", "130", "0")}}))
	result := imported(t, client, bank.ID, "statement.csv", "Date;Amount;Reference\n2026-12-01;130.00;123456\n", columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2"))
	if result.Paired != 1 {
		t.Fatalf("import: %+v", result)
	}
	client.Get("/invoices/"+itoa(inv.ID)).AssertOK().AssertProp("invoice.status", "paid")
}

func TestTheIssuersReferenceFormatDecidesWhatMatchesAMovement(t *testing.T) {
	for _, tc := range []struct {
		name, country, currency, reference, contactReference string
		exact                                                bool
	}{
		{"DE alphanumeric", "DE", "EUR", "INV-2024-07", "", false},
		{"DE digits", "DE", "EUR", "202407", "", true},
		{"CZ digits", "CZ", "CZK", "202407", "", true},
		{"CZ copied from the contact", "CZ", "CZK", "", "0202407", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, account := ownerClient(t)
			companyIn(t, client, account, tc.country)
			ledger := newBankAccount(client, tc.currency)
			onLedger(t, client, http.MethodPatch, ledger.ID, "", map[string]any{"pairing": true}, "LEDGER_ACCOUNT_SAVED")
			payer := addContact(t, client, map[string]any{"name": "Payer", "country": tc.country, "payment_reference": tc.contactReference})
			form := invoiceForm(payer.ID, map[string]any{"currency": tc.currency, "lines": []any{line("Design", "1", "100", "0")}})
			if tc.reference != "" {
				form["payment_reference"] = tc.reference
			}
			inv := issue(t, client, form)
			issue(t, client, form)
			other := addContact(t, client, map[string]any{"name": "Other", "country": tc.country})
			issue(t, client, invoiceForm(other.ID, map[string]any{"currency": tc.currency, "lines": []any{line("Design", "1", "100", "0")}}))
			imported(t, client, ledger.ID, "vypis.gpc", gpc(gpcLine{amount: 100, vs: "202407", name: "Buyer"}), nil)
			m := unpairedOf(client, "incoming")[0]
			pairingCandidates(client, "/bank/movements/"+itoa(m.ID), "").
				AssertProp("candidates.0.id", inv.ID).AssertProp("candidates.0.exact", tc.exact).AssertProp("candidates.1.exact", tc.exact).
				AssertPropCount("candidates", 3).AssertProp("candidates.2.exact", false)
		})
	}
}
