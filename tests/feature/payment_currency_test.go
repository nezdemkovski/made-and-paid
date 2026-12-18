package feature_test

import (
	"net/http"
	"testing"
)

func TestPaymentsReconcileAtTheCurrencyPrecision(t *testing.T) {
	for _, tc := range []struct{ country, currency, total, first, rest, zero, invalid string }{
		{"KW", "KWD", "0.307", "0.101", "0.206", "0.000", "0.0001"},
		{"JP", "JPY", "307", "101", "206", "0", "0.1"},
		{"DE", "EUR", "3.07", "1.01", "2.06", "0.00", "0.001"},
		{"CZ", "CZK", "3.07", "1.01", "2.06", "0.00", "0.001"},
	} {
		t.Run(tc.currency, func(t *testing.T) {
			s := newInvoicesAPI(t)
			companyIn(t, s.web, s.account, tc.country)
			bank := newBankAccount(s.web, tc.currency)
			inv := s.create(t, map[string]any{"currency": tc.currency, "lines": []any{line("Service", "1", tc.total, "0")}})
			path := s.on(inv.ID, "/payments")
			s.api.Get(s.on(inv.ID, "")).AssertOK().AssertJSONPath("paid_amount", tc.zero)
			assertAPIError(s.api.PostJSON(path, map[string]any{"amount": tc.invalid, "bank_account_id": bank.ID}), http.StatusBadRequest, "PAYMENT_PRECISION_INVALID").AssertJSONCount("errors.amount", 1)
			s.web.AssertDatabaseCount("invoice_payments", 0)
			s.api.PostJSON(path, map[string]any{"amount": tc.first, "bank_account_id": bank.ID}).AssertCreated().
				AssertJSONPath("total", tc.total).AssertJSONPath("payments.0.amount", tc.first).AssertJSONPath("remaining", tc.rest)
			s.api.PostJSON(path, map[string]any{"bank_account_id": bank.ID}).AssertCreated().
				AssertJSONPath("paid_amount", tc.total).AssertJSONPath("payments.1.amount", tc.rest).AssertJSONPath("remaining", tc.zero).AssertJSONPath("status", "paid")
			ledgerPage(s.web, bank.ID, "").AssertProp("ledgerAccount.balance", tc.total).AssertProp("ledgerAccount.movement_count", 2).
				AssertProp("movements.0.amount", tc.rest).AssertProp("movements.1.amount", tc.first)
			s.api.Delete(s.on(inv.ID, "/paid")).AssertOK().AssertJSONPath("paid_amount", tc.zero).AssertJSONPath("remaining", tc.total)
			ledgerPage(s.web, bank.ID, "").AssertProp("ledgerAccount.balance", tc.zero).AssertProp("ledgerAccount.movement_count", 0)
		})
	}
}

func TestForeignPaymentsRespectDocumentBankAndLocalPrecision(t *testing.T) {
	s := newInvoicesAPI(t)
	companyIn(t, s.web, s.account, "KW")
	bank := newBankAccount(s.web, "JPY")
	inv := s.create(t, map[string]any{"bank_account_id": bank.ID, "currency": "USD", "exchange_rate": "0.307", "lines": []any{line("Service", "1", "1", "0")}})
	path := s.on(inv.ID, "/payments")
	for _, f := range []map[string]any{
		{"amount": "0.001", "account_amount": "1"},
		{"amount": "1", "account_amount": "150.01"},
		{"amount": "1", "account_amount": "150", "local_amount": "0.3071"},
	} {
		assertAPIError(s.api.PostJSON(path, f), http.StatusBadRequest, "PAYMENT_PRECISION_INVALID")
	}
	s.api.PostJSON(path, map[string]any{"amount": "1", "account_amount": "150.00"}).AssertCreated().
		AssertJSONPath("payments.0.local_amount", "0.307").AssertJSONPath("payments.0.amount", "1.00")
	ledgerPage(s.web, bank.ID, "").AssertProp("ledgerAccount.balance", "150").AssertProp("movements.0.amount", "150")
}

func TestStatementAndManualEntriesUseTheBankCurrency(t *testing.T) {
	client, _ := ownerClient(t)
	bank := newBankAccount(client, "KWD")
	mapping := columns("date_column", "0", "amount_column", "1")
	content := "Date;Amount\n2026-11-02;0,307 KWD\n"
	imported(t, client, bank.ID, "amount.csv", content, mapping)
	imported(t, client, bank.ID, "amount.csv", "Date;Amount\n2026-11-02;0.3070\n", mapping)
	enterMovement(t, client, bank.ID, map[string]any{"amount": "-0.007", "paid_on": "2026-11-03"})
	ledgerPage(client, bank.ID, "").AssertProp("ledgerAccount.balance", "0.300").AssertProp("ledgerAccount.movement_count", 2)
	yen := newBankAccount(client, "JPY")
	importStatement(client, yen.ID, "amount.csv", "Date;Amount\n2026-11-02;1\n2026-11-03;2.5\n", mapping).AssertRedirectBackWithErrors("file")
	submit(t, client, http.MethodPost, "/bank/accounts/"+itoa(yen.ID)+"/movements", map[string]any{"amount": "0.01", "paid_on": "2026-11-03"}).AssertInvalid("amount")
	ledgerPage(client, yen.ID, "").AssertProp("ledgerAccount.movement_count", 0)
}

func TestOpeningBalancesMustFitTheSelectedCurrency(t *testing.T) {
	client, _ := ownerClient(t)
	confirmPassword(t, client)
	for _, path := range []string{"/settings/bank-accounts", "/bank/cash-registers"} {
		submit(t, client, http.MethodPost, path, map[string]any{"name": "Yen", "currency": "JPY", "initial_balance": "0.01"}).AssertInvalid("initial_balance")
	}
	bank := addBankAccount(t, client, map[string]any{"name": "Dinar", "currency": "KWD", "initial_balance": "0.307"})
	submit(t, client, http.MethodPut, "/settings/bank-accounts/"+itoa(bank.ID), map[string]any{"name": "Dinar", "currency": "EUR"}).AssertInvalid("initial_balance")
	submit(t, client, http.MethodPatch, "/bank/accounts/"+itoa(bank.ID), map[string]any{"currency": "EUR"}).AssertInvalid("initial_balance")
	ledgerPage(client, bank.ID, "").AssertProp("ledgerAccount.balance", "0.307").AssertProp("ledgerAccount.currency", "KWD")
	onLedger(t, client, http.MethodPatch, bank.ID, "", map[string]any{"currency": "JPY", "initial_balance": "1.00"}, "LEDGER_ACCOUNT_SAVED").
		AssertProp("ledgerAccount.currency", "JPY").AssertProp("ledgerAccount.balance", "1")
}

func TestStatementPaymentAndExpenseReconcileInDinars(t *testing.T) {
	s := newInvoicesAPI(t)
	companyIn(t, s.web, s.account, "KW")
	bank := newBankAccount(s.web, "KWD")
	inv := s.create(t, map[string]any{"currency": "KWD", "payment_reference": "307", "lines": []any{line("Service", "1", "0.307", "0")}})
	mapping := columns("date_column", "0", "credit_column", "1", "debit_column", "2", "payment_reference_column", "3")
	imported(t, s.web, bank.ID, "credit.csv", "Date;Credit;Debit;Reference\n2026-11-03;0.307;0;307\n", mapping)
	s.api.Get(s.on(inv.ID, "")).AssertOK().AssertJSONPath("status", "paid").AssertJSONPath("paid_amount", "0.307")
	e := apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, map[string]any{
		"currency": "USD", "exchange_rate": "0.307", "lines": []any{line("Rent", "1", "1", "0")},
	}))
	path := s.path("/expenses/" + itoa(e.ID))
	s.api.PostJSON(path+"/payments", map[string]any{"bank_account_id": bank.ID, "account_amount": "0.307"}).AssertCreated().AssertJSONPath("amount", "1.00")
	s.api.Get(path).AssertOK().AssertJSONPath("payments.0.local_amount", "0.307").AssertJSONPath("status", "paid")
	ledgerPage(s.web, bank.ID, "").AssertProp("ledgerAccount.balance", "0.000").AssertProp("ledgerAccount.movement_count", 2).
		AssertProp("movements.0.amount", "-0.307").AssertProp("movements.1.amount", "0.307")
}
