package feature_test

import (
	"maps"
	"net/http"
	"testing"

	"go.laravel.com/db"
)

func TestAPartialPaymentKeepsTheExpenseOpenUntilItIsPaid(t *testing.T) {
	client, _ := ownerClient(t)
	e := mixedRateEuroExpense(t, client)

	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "100"}, "PAYMENT_RECORDED").
		AssertFlash("toast.params.amount", "100").AssertFlash("toast.params.paid_on", "2026-11-05").
		AssertProp("expense.total", "146.07").AssertProp("expense.status", "open").AssertProp("expense.paid_amount", "100.00").
		AssertProp("expense.remaining", "46.07").AssertProp("expense.total_local", "3656.23").AssertProp("expense.remaining_local", "1153.23").
		AssertProp("expense.payments.0.payment_reference", "777").AssertProp("expense.actions.unpay", true)
	full := onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-06", "amount": "46.07"}, "PAYMENT_RECORDED").
		AssertProp("expense.status", "paid").AssertProp("expense.display_status", "paid").AssertProp("expense.paid_on", "2026-11-06").
		AssertProp("expense.remaining", "0.00").AssertProp("expense.remaining_local", "0.00").AssertProp("expense.actions.record_payment", false).
		Prop[struct {
		Payments []struct {
			ID int64 `json:"id"`
		} `json:"payments"`
	}]("expense")

	second := "/payments/" + itoa(full.Payments[1].ID)
	onExpense(t, client, http.MethodDelete, e.ID, second, nil, "PAYMENT_REMOVED").
		AssertProp("expense.status", "open").AssertProp("expense.paid_on", nil).AssertProp("expense.paid_amount", "100.00").
		AssertProp("expense.remaining_local", "1153.23")
	assertErrorPage(submit(t, client, http.MethodDelete, "/expenses/"+itoa(e.ID)+second, nil), http.StatusNotFound)
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-07", "amount": "46.07", "mark_as_paid": false}, "PAYMENT_RECORDED").
		AssertProp("expense.status", "open")
	onExpense(t, client, http.MethodDelete, e.ID, "/paid", nil, "EXPENSE_UNPAID").AssertProp("expense.payments", []any{})
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "100"}, "PAYMENT_RECORDED")
	refusedOnExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-06", "amount": "-1"}).AssertRedirectBackWithErrors("amount")
	refusedOnExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"amount": "1"}).AssertRedirectBackWithErrors("paid_on")
	onExpense(t, client, http.MethodPost, e.ID, "/paid", map[string]any{"paid_on": "2026-11-08"}, "EXPENSE_PAID").
		AssertProp("expense.status", "paid").AssertProp("expense.payments.1.amount", "46.07").AssertProp("expense.remaining", "0.00")
}

func TestAnExpenseIsPaidAtOnceAndUnpaidAgain(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-20"))
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"lines": []any{line("Nájem", "1", "1210", "0")}}))

	onExpense(t, client, http.MethodPost, e.ID, "/paid", nil, "EXPENSE_PAID").
		AssertProp("expense.status", "paid").AssertProp("expense.paid_on", "2026-11-20").AssertProp("expense.payments.0.amount", "1210.00")
	onExpense(t, client, http.MethodDelete, e.ID, "/paid", nil, "EXPENSE_UNPAID").
		AssertProp("expense.status", "open").AssertProp("expense.paid_amount", "0.00").AssertProp("expense.payments", []any{})
	onExpense(t, client, http.MethodPost, e.ID, "/paid", map[string]any{"paid_on": "2026-11-10"}, "EXPENSE_PAID").AssertProp("expense.paid_on", "2026-11-10")
	client.AssertDatabaseCount("expense_payments", 1)

	onExpense(t, client, http.MethodPut, e.ID, "", expenseForm(supplier.ID, map[string]any{"lines": []any{line("Nájem", "1", "1500", "0")}}), "EXPENSE_SAVED").
		AssertProp("expense.status", "open").AssertProp("expense.paid_on", nil).AssertProp("expense.remaining", "290.00")
}

func TestAnExpenseIsPaidFromABankAccountInItsCurrency(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	withBankAccount(client)
	euro := addBankAccount(t, client, map[string]any{"name": "Eurový", "currency": "EUR", "number": "2001234568/2010"})
	foreign := stranger(client)
	alien := addBankAccount(t, foreign, map[string]any{"name": "Cizí", "currency": "CZK", "number": "1/0100"})
	e := record(t, client, expenseForm(supplier.ID, nil))

	czk := expensePage(client, e.ID).AssertProp("expense.payment_accounts.0.name", "Fio").
		AssertProp("expense.payment_accounts.1.name", "Pokladna").AssertPropCount("expense.payment_accounts", 2).
		Prop[int64]("expense.payment_bank_account_id")
	refusedOnExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1000", "bank_account_id": euro.ID}).
		AssertRedirectBackWithErrors("bank_account_id")
	refusedOnExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1000", "bank_account_id": alien.ID}).
		AssertRedirectBackWithErrors("bank_account_id")
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "400", "bank_account_id": czk, "mark_as_paid": true}, "PAYMENT_RECORDED").
		AssertProp("expense.payments.0.bank_account_name", "Fio").AssertProp("expense.status", "paid").AssertProp("expense.remaining", "600.00")
	client.AssertDatabaseCount("expense_payments", 1)
}

type paymentAccount struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Foreign bool   `json:"foreign"`
}

func paymentAccountNames(list []paymentAccount) map[string]bool {
	names := map[string]bool{}
	for _, a := range list {
		names[a.Name] = a.Foreign
	}
	return names
}

func assertPaymentAccounts(t *testing.T, got []paymentAccount, want map[string]bool) {
	t.Helper()
	if names := paymentAccountNames(got); !maps.Equal(names, want) {
		t.Errorf("the payment accounts are %v (name → foreign), want %v", names, want)
	}
}

func accountByName(list []paymentAccount, name string) int64 {
	for _, a := range list {
		if a.Name == name {
			return a.ID
		}
	}
	return 0
}

func TestAnInvoiceIsPaidOnlyToAccountsInItsCurrencyOrItsOwnBankAccount(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	withBankAccount(client)
	addCashRegister(t, client, map[string]any{"name": "Kasa EUR", "currency": "EUR"})
	inCzk := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Služba", "1", "1000", "0")}}))
	inEur := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "25", "lines": []any{line("Služba", "1", "100", "0")}}))

	czkAccounts := invoicePage(client, inCzk.ID).Prop[[]paymentAccount]("paymentAccounts")
	assertPaymentAccounts(t, czkAccounts, map[string]bool{"Fio": false, "Pokladna": false})
	eurAccounts := invoicePage(client, inEur.ID).Prop[[]paymentAccount]("paymentAccounts")
	assertPaymentAccounts(t, eurAccounts, map[string]bool{"Fio": true, "Kasa EUR": false})

	fio, kasaEur := accountByName(eurAccounts, "Fio"), accountByName(eurAccounts, "Kasa EUR")
	page := client.From("/invoices/" + itoa(inCzk.ID))
	submit(t, page, http.MethodPost, "/invoices/"+itoa(inCzk.ID)+"/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1000", "bank_account_id": kasaEur}).
		AssertRedirectBackWithErrors("bank_account_id")
	page = client.From("/invoices/" + itoa(inEur.ID))
	submit(t, page, http.MethodPost, "/invoices/"+itoa(inEur.ID)+"/payments", map[string]any{"paid_on": "2026-11-05", "amount": "100", "bank_account_id": fio}).
		AssertRedirectBackWithErrors("account_amount")
	onInvoice(t, client, http.MethodPost, inEur.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "100", "bank_account_id": fio, "account_amount": "2503.50"}).
		AssertProp("invoice.status", "paid").AssertProp("invoice.payments.0.amount", "100.00")
	client.AssertDatabaseHas("bank_movements", db.Values{"bank_account_id": fio, "amount": "2503.50"})
	client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inEur.ID, "amount": "100.00", "account_amount": "2503.50"})
	client.AssertDatabaseMissing("invoice_payments", db.Values{"invoice_id": inCzk.ID})
}

func TestAForeignCurrencyExpenseIsPaidFromItsCashRegisterOrTheBankAccountInItsCurrency(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	withBankAccount(client)
	addCashRegister(t, client, map[string]any{"name": "Kasa EUR", "currency": "EUR"})
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"currency": "EUR", "exchange_rate": "25", "lines": []any{line("Licence", "1", "40", "0")}}))

	page := expensePage(client, e.ID)
	accounts := page.Prop[[]paymentAccount]("expense.payment_accounts")
	assertPaymentAccounts(t, accounts, map[string]bool{"Fio": true, "Kasa EUR": false})
	page.AssertProp("expense.payment_bank_account_id", accountByName(accounts, "Kasa EUR"))

	fio := accountByName(accounts, "Fio")
	refusedOnExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "40", "bank_account_id": fio}).
		AssertRedirectBackWithErrors("account_amount")
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "40", "bank_account_id": fio, "account_amount": "1001"}, "PAYMENT_RECORDED").
		AssertProp("expense.status", "paid")
	client.AssertDatabaseHas("bank_movements", db.Values{"bank_account_id": fio, "amount": "-1001.00"})
	client.AssertDatabaseCount("expense_payments", 1)
}

func TestExpensePaymentCanDebitANonDefaultDomesticBank(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	first := addBankAccount(t, client, map[string]any{"name": "Fio", "currency": "CZK"})
	second := addBankAccount(t, client, map[string]any{"name": "KB", "currency": "CZK"})
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"currency": "EUR", "exchange_rate": "24", "lines": []any{line("Licence", "1", "100", "0")}}))
	expensePage(client, e.ID).AssertProp("expense.payment_bank_account_id", first.ID)
	euro := addBankAccount(t, client, map[string]any{"name": "Euro", "currency": "EUR"})
	addCashRegister(t, client, map[string]any{"name": "Kasa EUR", "currency": "EUR"})
	check := func() {
		t.Helper()
		accounts := expensePage(client, e.ID).AssertProp("expense.payment_bank_account_id", euro.ID).Prop[[]paymentAccount]("expense.payment_accounts")
		assertPaymentAccounts(t, accounts, map[string]bool{"Fio": true, "KB": true, "Euro": false, "Kasa EUR": false})
	}
	check()
	submit(t, client, http.MethodPut, "/settings/bank-accounts/"+itoa(second.ID), map[string]any{"name": "KB", "currency": "CZK", "is_default": true}).AssertRedirect("/settings/bank-accounts")
	check()
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "40", "bank_account_id": first.ID, "account_amount": "1001"}, "PAYMENT_RECORDED").AssertProp("expense.status", "open").AssertProp("expense.remaining", "60.00")
	client.AssertDatabaseHas("bank_movements", db.Values{"bank_account_id": first.ID, "amount": "-1001.00"})
	client.AssertDatabaseMissing("bank_movements", db.Values{"bank_account_id": second.ID})
	client.AssertDatabaseMissing("bank_movements", db.Values{"bank_account_id": euro.ID})
}

func TestExpensePaymentSuggestsTheLocalAmountForTheEnteredPayment(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-15"))
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"currency": "EUR", "exchange_rate": "24", "lines": []any{line("Licence", "1", "100", "0")}}))
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "24.51"}).AssertValid()
	path := "/expenses/" + itoa(e.ID)
	query := map[string]any{"payment_date": "2026-12-15", "payment_amount": "100"}
	lookUpOnForm(client, path, "paymentQuote", query).AssertProp("paymentQuote.local", "2451.00")
	query["payment_amount"] = "40"
	lookUpOnForm(client, path, "paymentQuote", query).AssertProp("paymentQuote.local", "980.40").AssertProp("paymentQuote.amount", "40").AssertProp("paymentQuote.date", "2026-12-15").AssertProp("paymentQuote.expense_id", e.ID)
	delete(query, "payment_date")
	lookUpOnForm(client, path, "paymentQuote", query).AssertProp("paymentQuote.local", nil)
}
