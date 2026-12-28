package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
)

func TestECBPaymentRateNeverReplacesTheGermanDocumentRate(t *testing.T) {
	for _, tc := range []struct{ payment, publication, quote, want string }{
		{"2026-12-13", "2026-12-11", "1.2", "12.63"},
		{"2026-12-14", "2026-12-14", "1.25", "12.12"},
		{"2026-04-06", "2026-04-02", "1.25", "12.12"},
		{"2026-12-15", "", "", ""},
	} {
		t.Run(tc.payment, func(t *testing.T) {
			client, account := ownerClient(t)
			client.TravelTo(day(t, "2026-12-24"))
			companyIn(t, client, account, "DE")
			bank := addBankAccount(t, client, map[string]any{"name": "USD", "currency": "USD"})
			buyer := addContact(t, client, map[string]any{"country": "DE", "name": "Buyer"})
			fx := withBundesbank(client)
			lookUpOnForm(client, "/invoices/create", "exchangeRate", map[string]any{"rate_currency": "USD", "rate_date": "2026-12-14"}).AssertProp("exchangeRate.rate", nil)
			inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"bank_account_id": bank.ID, "currency": "USD", "issued_on": "2026-01-31", "taxable_fulfillment_due": "2026-01-31", "lines": []any{line("Design", "1", "100", "0")}}))
			fx.AssertSentCount(1)
			payment := map[string]any{"paid_on": tc.payment, "amount": "15.15"}
			if tc.want == "" {
				path := "/invoices/" + itoa(inv.ID)
				assertFlashedError(submit(t, client.From(path), http.MethodPost, path+"/payments", payment), "PAYMENT_LOCAL_AMOUNT_REQUIRED")
				client.AssertDatabaseCount("invoice_payments", 0)
				client.AssertDatabaseCount("bank_movements", 0)
				payment["local_amount"] = "12"
				onInvoice(t, client, http.MethodPost, inv.ID, "/payments", payment)
				client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "local_amount": "12.00", "rate_provider": nil})
			} else {
				onInvoice(t, client, http.MethodPost, inv.ID, "/payments", payment)
				client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "local_amount": tc.want, "rate_provider": "ECB", "rate_published_on": tc.publication, "units_per_euro": tc.quote})
			}
			fx.AssertSentCount(2)
			client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "exchange_rate": "0.8519338899301414"})
		})
	}
}

func TestECBExpenseStoresPublishedQuoteAndRespectsFixedRate(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-24"))
	companyIn(t, client, account, "DE")
	bank := addBankAccount(t, client, map[string]any{"name": "USD", "currency": "USD"})
	supplier := addContact(t, client, map[string]any{"name": "Studio", "country": "DE"})
	expense := record(t, client, expenseForm(supplier.ID, map[string]any{"currency": "USD", "exchange_rate": "0.91", "lines": []any{line("Design", "1", "120", "0")}}))
	fx := withBundesbank(client)
	payment := map[string]any{"amount": "60", "bank_account_id": bank.ID, "paid_on": "2026-12-13"}
	onExpense(t, client, http.MethodPost, expense.ID, "/payments", payment, "PAYMENT_RECORDED").AssertProp("expense.payments.0.rate_provider", "ECB").AssertProp("expense.payments.0.local_amount", "50.00")
	client.AssertDatabaseHas("expense_payments", db.Values{"expense_id": expense.ID, "rate_published_on": "2026-12-11", "units_per_euro": "1.2"})
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "USD", "rate": "0.9"}).AssertValid()
	payment["paid_on"] = "2026-12-14"
	onExpense(t, client, http.MethodPost, expense.ID, "/payments", payment, "PAYMENT_RECORDED").AssertProp("expense.payments.1.local_amount", "54.00")
	fx.AssertSentCount(1)
}

func TestGermanForeignStatementDefersECBConversionUntilManualPairing(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-24"))
	companyIn(t, client, account, "DE")
	bank := newBankAccount(client, "USD")
	buyer := addContact(t, client, map[string]any{"country": "DE", "name": "Buyer"})
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "USD", "exchange_rate": "0.92", "payment_reference": "INV-42", "lines": []any{line("Design", "1", "100", "0")}}))
	fx := httpclienttest.New(client).Respond(bundesbankEndpoint, httpclienttest.FailedConnection()).PreventStrayRequests()
	cols := columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2")
	result := imported(t, client, bank.ID, "usd.csv", "Date;Amount;Reference\n2026-12-15;100.00;INV-42\n", cols)
	if result.Unpaired != 1 || result.Imported != 1 || result.Paired != 0 {
		t.Fatalf("import %+v", result)
	}
	fx.AssertNothingSent()
	movement := unpairedOf(client, "incoming")[0]
	path := "/bank/movements/" + itoa(movement.ID)
	assertFlashedError(submit(t, client.From(path), http.MethodPost, path+"/pairing", map[string]any{"invoice_id": inv.ID}), "EXCHANGE_RATE_UNAVAILABLE")
	client.AssertDatabaseCount("invoice_payments", 0)
	client.AssertDatabaseHas("bank_movements", db.Values{"id": movement.ID, "pairing_state": "unpaired"})
	submit(t, client.From(path), http.MethodPost, path+"/pairing", map[string]any{"invoice_id": inv.ID, "local_amount": "92.001"}).AssertRedirectBackWithErrors("local_amount")
	client.AssertDatabaseCount("invoice_payments", 0)
	onMovement(t, client, path, "/pairing", map[string]any{"invoice_id": inv.ID, "local_amount": "91.03"}, "MOVEMENT_PAIRED").AssertProp("movement.pairing_state", "paired")
	client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "amount": "100", "local_amount": "91.03", "rate_provider": nil})
	client.AssertDatabaseCount("bank_movements", 1)
	fx.AssertSentCount(1)
}

func TestGermanExpenseStatementUsesManualEurosOrMatchingFixedPeriod(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-24"))
	companyIn(t, client, account, "DE")
	bank := newBankAccount(client, "USD")
	onLedger(t, client, http.MethodPatch, bank.ID, "", map[string]any{"expense_pairing": true}, "LEDGER_ACCOUNT_SAVED")
	supplier := addContact(t, client, map[string]any{"country": "DE", "name": "Studio"})
	for _, ref := range []string{"EXP-1", "EXP-2"} {
		record(t, client, expenseForm(supplier.ID, map[string]any{"payment_reference": ref, "currency": "USD", "exchange_rate": "0.92", "lines": []any{line("Design", "1", "100", "0")}}))
	}
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "USD", "rate": "0.9", "valid_from": "2026-12-16", "valid_until": "2026-12-31"}).AssertValid()
	fx := httpclienttest.New(client).PreventStrayRequests()
	cols := columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2")
	result := imported(t, client, bank.ID, "usd.csv", "Date;Amount;Reference\n2026-12-15;-100.00;EXP-1\n2026-12-16;-100.00;EXP-2\n", cols)
	if result.Unpaired != 1 || result.Paired != 1 {
		t.Fatalf("import %+v", result)
	}
	client.AssertDatabaseHas("expense_payments", db.Values{"payment_reference": "EXP-2", "local_amount": "90.00"})
	movement := unpairedOf(client, "outgoing")[0]
	path := "/bank/movements/" + itoa(movement.ID)
	expense := pairingCandidates(client, path, "").Prop[int64]("candidates.0.id")
	onMovement(t, client, path, "/pairing", map[string]any{"expense_id": expense, "local_amount": "91.03"}, "MOVEMENT_PAIRED").AssertProp("movement.pairing_state", "paired")
	client.AssertDatabaseHas("expense_payments", db.Values{"payment_reference": "EXP-1", "amount": "100", "local_amount": "91.03"})
	client.AssertDatabaseCount("bank_movements", 2)
	fx.AssertNothingSent()
}
