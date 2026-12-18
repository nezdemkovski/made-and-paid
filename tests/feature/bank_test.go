package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type ledgerAccount struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	Currency       string `json:"currency"`
	Balance        string `json:"balance"`
	MovementCount  int    `json:"movement_count"`
	CurrencyLocked bool   `json:"currency_locked"`
	Deletable      bool   `json:"deletable"`
}

type movementView struct {
	ID               int64   `json:"id"`
	Amount           string  `json:"amount"`
	Origin           string  `json:"origin"`
	PaymentReference *string `json:"payment_reference"`
	Note             *string `json:"note"`
	PairingState     string  `json:"pairing_state"`
	Unpaired         bool    `json:"unpaired"`
	ContactName      *string `json:"contact_name"`
	Document         *struct {
		Type   string `json:"type"`
		ID     int64  `json:"id"`
		Number string `json:"number"`
	} `json:"document"`
}

type accountLedger struct {
	Account   ledgerAccount  `json:"account"`
	Movements []movementView `json:"movements"`
}

func ledgerAccounts(client *laraveltest.Client) []ledgerAccount {
	return client.Get("/bank/accounts").AssertOK().AssertInertia("Bank/Accounts/Index").Prop[[]ledgerAccount]("ledgerAccounts")
}

func cashRegister(t *testing.T, client *laraveltest.Client) ledgerAccount {
	t.Helper()
	for _, a := range ledgerAccounts(client) {
		if a.Kind == "cash" && a.Name == "Pokladna" {
			return a
		}
	}
	t.Fatal("no cash register")
	return ledgerAccount{}
}

func ledgerPage(client *laraveltest.Client, id int64, query string) *webtest.Response {
	return client.Get("/bank/accounts/" + itoa(id) + query).AssertOK().AssertInertia("Bank/Accounts/Show")
}

func ledgerOf(client *laraveltest.Client, id int64) accountLedger {
	page := ledgerPage(client, id, "")
	return accountLedger{Account: page.Prop[ledgerAccount]("ledgerAccount"), Movements: page.Prop[[]movementView]("movements")}
}

func bankOverview(client *laraveltest.Client) *webtest.Response {
	return client.Get("/bank").AssertOK().AssertInertia("Bank/Overview")
}

func onLedger(t *testing.T, client *laraveltest.Client, method string, id int64, path string, body any, code string) *webtest.Response {
	t.Helper()
	return submit(t, client, method, "/bank/accounts/"+itoa(id)+path, body).
		AssertRedirect("/bank/accounts/"+itoa(id)).AssertInertia("Bank/Accounts/Show").AssertFlash("toast.code", code)
}

func enterMovement(t *testing.T, client *laraveltest.Client, accountID int64, body map[string]any) movementView {
	t.Helper()
	list := onLedger(t, client, http.MethodPost, accountID, "/movements", body, "MOVEMENT_CREATED").Prop[[]movementView]("movements")
	var newest movementView
	for _, m := range list {
		if m.ID > newest.ID {
			newest = m
		}
	}
	return newest
}

func movementPage(client *laraveltest.Client, id int64) *webtest.Response {
	return client.Get("/bank/movements/" + itoa(id)).AssertOK().AssertInertia("Bank/Movements/Show")
}

func addCashRegister(t *testing.T, client *laraveltest.Client, body map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client, http.MethodPost, "/bank/cash-registers", body).
		AssertRedirectContains("/bank/accounts/").AssertInertia("Bank/Accounts/Show").AssertFlash("toast.code", "CASH_REGISTER_CREATED")
}

func newBankAccount(client *laraveltest.Client, currency string) ledgerAccount {
	name := "Fio " + currency
	client.Post("/settings/user/confirm-password", url.Values{"password": {factoryPassword}}).AssertValid()
	listed := client.Post("/settings/bank-accounts", url.Values{"name": {name}, "currency": {currency}, "number": {"2000145399/0800"}}).
		AssertRedirect("/settings/bank-accounts").Prop[[]bankAccount]("bankAccounts")
	var added int64
	for _, a := range listed {
		if a.Name == name {
			added = max(added, a.ID)
		}
	}
	return ledgerOf(client, added).Account
}

func TestTheBankStartsWithOneCashRegisterInTheAccountsCurrency(t *testing.T) {
	client, account := ownerClient(t)

	bankOverview(client).AssertPropCount("ledgerAccounts", 1).
		AssertProp("ledgerAccounts.0.name", "Pokladna").AssertProp("ledgerAccounts.0.kind", "cash").
		AssertProp("ledgerAccounts.0.currency", "CZK").AssertProp("ledgerAccounts.0.balance", "0.00").AssertProp("recent", []any{})
	if n := len(ledgerAccounts(client)); n != 1 {
		t.Fatalf("%d ledger accounts", n)
	}
	client.AssertDatabaseCount("bank_accounts", 1)
	client.AssertDatabaseHas("bank_accounts", db.Values{"account_id": account.ID, "kind": "cash", "is_default": false})

	newBankAccount(client, "EUR")
	list := ledgerAccounts(client)
	if len(list) != 2 || list[0].Kind != "cash" || list[1].Kind != "bank" {
		t.Fatalf("cash registers first: %+v", list)
	}
}

func TestAnExpensePaidInCashIsBookedOnTheCashRegister(t *testing.T) {
	client, _ := ownerClient(t)
	cash := cashRegister(t, client)
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"payment_reference": "555", "lines": []any{line("Papír", "1", "1210", "0")}}))

	expensePage(client, e.ID).AssertProp("expense.payment_accounts.0.id", cash.ID)
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1210", "bank_account_id": cash.ID}, "PAYMENT_RECORDED").
		AssertProp("expense.status", "paid").AssertProp("expense.payments.0.bank_account_name", "Pokladna")

	ledger := ledgerOf(client, cash.ID)
	if len(ledger.Movements) != 1 || ledger.Account.Balance != "-1210.00" {
		t.Fatalf("ledger: %+v", ledger)
	}
	m := ledger.Movements[0]
	if m.Amount != "-1210.00" || m.Origin != "payment" || m.PaymentReference != nil || m.Document == nil ||
		m.Document.Type != "expense" || m.Document.Number != *e.Number || m.ContactName == nil || *m.ContactName != supplier.Name {
		t.Fatalf("movement: %+v", m)
	}

	onExpense(t, client, http.MethodDelete, e.ID, "/paid", nil, "EXPENSE_UNPAID")
	client.AssertDatabaseCount("bank_movements", 0)
}

func TestAnInvoicePaymentLandsOnItsBankAccountInTheSameCurrency(t *testing.T) {
	client, _ := ownerClient(t)
	czk := newBankAccount(client, "CZK")
	eur := newBankAccount(client, "EUR")
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Vývoj", "1", "2500", "0")}}))
	path := "/invoices/" + itoa(inv.ID)

	offered := invoicePage(client, inv.ID).AssertProp("paymentAccounts.0.id", czk.ID).Prop[[]paymentAccount]("paymentAccounts")
	if accountByName(offered, "Fio EUR") != 0 {
		t.Errorf("a CZK invoice offers the EUR account: %+v", offered)
	}
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1000", "bank_account_id": czk.ID})
	submit(t, client.From(path), http.MethodPost, path+"/payments", map[string]any{"paid_on": "2026-11-06", "amount": "500", "bank_account_id": eur.ID}).
		AssertRedirectBackWithErrors("bank_account_id")
	foreign := addBankAccount(t, stranger(client), map[string]any{"name": "Cizí", "currency": "CZK"})
	submit(t, client.From(path), http.MethodPost, path+"/payments", map[string]any{"paid_on": "2026-11-06", "amount": "1", "bank_account_id": foreign.ID}).
		AssertRedirectBackWithErrors("bank_account_id")

	ledger := ledgerOf(client, czk.ID)
	if len(ledger.Movements) != 1 || ledger.Account.Balance != "1000.00" || ledger.Movements[0].Document.Number != *inv.Number ||
		ledger.Movements[0].PaymentReference == nil || *ledger.Movements[0].PaymentReference != *inv.PaymentReference {
		t.Fatalf("CZK ledger: %+v", ledger)
	}
	csv := client.Get("/bank/accounts/" + itoa(czk.ID) + "/export").AssertOK().Body
	assertContains(t, csv, *inv.Number, *inv.PaymentReference, buyer.Name)
	if got := ledgerOf(client, eur.ID); len(got.Movements) != 0 {
		t.Fatalf("a payment in another currency was booked: %+v", got)
	}

	onInvoice(t, client, http.MethodPost, inv.ID, "/paid", nil)
	if got := ledgerOf(client, czk.ID); got.Account.Balance != "2500.00" || len(got.Movements) != 2 {
		t.Fatalf("the rest paid at once on the invoice's account: %+v", got.Account)
	}
	onInvoice(t, client, http.MethodDelete, inv.ID, "/paid", nil)
	client.AssertDatabaseCount("bank_movements", 0)
}

func TestALedgerPageKeepsTheSharedAccount(t *testing.T) {
	client, account := ownerClient(t)
	fio := addBankAccount(t, client, map[string]any{"name": "Fio", "currency": "CZK"})

	for _, path := range []string{"/bank", "/bank/accounts"} {
		client.Get(path).AssertOK().AssertProp("accounts.0.name", account.Name).AssertProp("accounts.0.current", true).
			AssertPropCount("accounts", 1).AssertProp("ledgerAccounts.0.name", "Pokladna").AssertProp("ledgerAccounts.1.id", fio.ID)
	}
	ledgerPage(client, fio.ID, "").AssertProp("ledgerAccount.name", "Fio").
		AssertProp("account.id", account.ID).AssertProp("account.sections", []string{"invoices", "expenses", "reports", "contacts", "settings"})
}

func TestBankOverviewLoadsTenLatestMovementsPerLedgerInOneRead(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, &queries)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	cash := cashRegister(t, client)
	bank := newBankAccount(client, "CZK")
	for i := 1; i <= 11; i++ {
		enterMovement(t, client, cash.ID, map[string]any{"paid_on": "2026-03-10", "amount": itoa(int64(i))})
	}
	old := enterMovement(t, client, bank.ID, map[string]any{"paid_on": "2026-03-01", "amount": "7"})
	newest := enterMovement(t, client, bank.ID, map[string]any{"paid_on": "2026-04-01", "amount": "8"})
	before := queries.CountFrom("bank_movements")
	page := bankOverview(client)
	page.AssertProp("recent.0.amount", "11.00").AssertProp("recent.9.amount", "2.00").
		AssertProp("recent.10.id", newest.ID).AssertProp("recent.11.id", old.ID).AssertPropCount("recent", 12)
	if n := queries.CountFrom("bank_movements") - before; n != 1 {
		t.Errorf("recent movements took %d reads", n)
	}
	before = queries.CountFrom("bank_movements")
	page.ReloadOnly("ledgerAccounts").AssertOK().AssertPropMissing("recent")
	if queries.CountFrom("bank_movements") != before {
		t.Error("refreshing balances also loaded recent movements")
	}
}

func TestAMovementIsEnteredChangedAndDeletedByHand(t *testing.T) {
	client, _ := ownerClient(t)
	register := addCashRegister(t, client, map[string]any{"name": "Příruční pokladna", "currency": "czk", "initial_balance": "1000"}).
		AssertProp("ledgerAccount.kind", "cash").AssertProp("ledgerAccount.currency", "CZK").AssertProp("ledgerAccount.balance", "1000.00").Prop[ledgerAccount]("ledgerAccount")
	accounts := "/bank/accounts/" + itoa(register.ID)

	m := enterMovement(t, client, register.ID, map[string]any{"paid_on": "2026-11-05", "amount": "-100", "payment_reference": "123", "note": "Poštovné"})
	movementPage(client, m.ID).AssertProp("movement.origin", "manual").AssertProp("movement.payment_reference", nil).
		AssertProp("movement.note", "Poštovné").AssertProp("movement.bank_account_name", "Příruční pokladna")
	if got := ledgerOf(client, register.ID).Account; got.Balance != "900.00" || !got.CurrencyLocked || got.Deletable {
		t.Fatalf("after a movement: %+v", got)
	}
	path := "/bank/movements/" + itoa(m.ID)
	submit(t, client, http.MethodPut, path, map[string]any{"paid_on": "2026-11-05", "amount": "-150", "note": "Poštovné"}).
		AssertRedirect(path).AssertInertia("Bank/Movements/Show").AssertFlash("toast.code", "MOVEMENT_SAVED").AssertProp("movement.amount", "-150.00")
	movementPage(client, m.ID).AssertProp("movement.amount", "-150.00")
	submit(t, client.From(path), http.MethodPut, path, map[string]any{"paid_on": "2026-11-05", "amount": "0"}).AssertRedirectBackWithErrors("amount")
	submit(t, client.From(accounts), http.MethodPost, accounts+"/movements", map[string]any{"amount": "1"}).AssertRedirectBackWithErrors("paid_on")

	bank := newBankAccount(client, "CZK")
	inBank := enterMovement(t, client, bank.ID, map[string]any{"paid_on": "2026-11-05", "amount": "5", "payment_reference": "123"})
	if inBank.PaymentReference == nil || *inBank.PaymentReference != "123" {
		t.Fatalf("a bank movement keeps its symbol: %+v", inBank)
	}

	submit(t, client, http.MethodDelete, path, nil).AssertRedirect(accounts).AssertFlash("toast.code", "MOVEMENT_DELETED")
	assertErrorPage(client.Get(path), http.StatusNotFound)
	if got := ledgerOf(client, register.ID).Account; got.Balance != "1000.00" || got.MovementCount != 0 {
		t.Fatalf("after deleting: %+v", got)
	}
}

func TestAPaymentsMovementChangesOnlyWithThePayment(t *testing.T) {
	client, _ := ownerClient(t)
	cash := cashRegister(t, client)
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, nil))
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1000", "bank_account_id": cash.ID}, "PAYMENT_RECORDED")
	m := ledgerOf(client, cash.ID).Movements[0]

	path := "/bank/movements/" + itoa(m.ID)
	assertFlashedError(submit(t, client.From(path), http.MethodPut, path, map[string]any{"paid_on": "2026-11-05", "amount": "-1"}), "MOVEMENT_NOT_MANUAL")
	assertFlashedError(submit(t, client.From(path), http.MethodDelete, path, nil), "MOVEMENT_NOT_MANUAL").AssertInertia("Bank/Movements/Show")
}

func TestTheLedgerIsFilteredAndExportedAsCsv(t *testing.T) {
	client, _ := ownerClient(t)
	preferCzechNotices(t, client)
	register := addCashRegister(t, client, map[string]any{"name": "Pokladna export", "currency": "CZK"}).Prop[ledgerAccount]("ledgerAccount")
	accounts := "/bank/accounts/" + itoa(register.ID)
	enterMovement(t, client, register.ID, map[string]any{"paid_on": "2026-03-05", "amount": "250.5", "note": "Tržba"})
	enterMovement(t, client, register.ID, map[string]any{"paid_on": "2026-03-20", "amount": "-40", "note": "Káva; mléko"})
	enterMovement(t, client, register.ID, map[string]any{"paid_on": "2026-05-05", "amount": "-40", "note": "Mimo rozsah"})

	ledgerPage(client, register.ID, "?from=2026-03-01&to=2026-03-31").AssertPropCount("movements", 2).
		AssertProp("movements.0.note", "Káva; mléko").AssertProp("ledgerAccount.balance", "170.50").AssertProp("filters.from", "2026-03-01")

	res := client.Get(accounts+"/export?from=2026-03-01&to=2026-03-31").AssertOK().
		AssertHeader("Content-Type", "text/csv; charset=utf-8").
		AssertHeader("Content-Disposition", `attachment; filename="Pokladna-export-2026-03-01-2026-03-31.csv"`)
	csv := string(res.Body)
	want := "\ufeffDatum platby;Částka;Měna;Podklad;VS;Protistrana;Účet protistrany;Poznámka\r\n" +
		"2026-03-05;250,50;CZK;Pohyb;;;;Tržba\r\n" +
		"2026-03-20;-40,00;CZK;Pohyb;;;;\"Káva; mléko\"\r\n"
	if csv != want {
		t.Fatalf("csv:\n%q\nwant\n%q", csv, want)
	}
	client.Get(accounts+"/export").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="Pokladna-export-zacatek-dnes.csv"`)
}

func TestCashRegistersAreAddedAndDeletedWhileUnused(t *testing.T) {
	client, _ := ownerClient(t)
	cash := cashRegister(t, client)
	euro := addCashRegister(t, client, map[string]any{"name": "Pokladna EUR", "currency": "EUR"}).
		AssertProp("ledgerAccount.deletable", true).Prop[ledgerAccount]("ledgerAccount")
	submit(t, client.From("/bank"), http.MethodPost, "/bank/cash-registers", map[string]any{"name": "", "currency": "XYZ"}).
		AssertRedirectBackWithErrors("name", "currency")

	submit(t, client, http.MethodDelete, "/bank/cash-registers/"+itoa(euro.ID), nil).
		AssertRedirect("/bank").AssertInertia("Bank/Overview").AssertFlash("toast.code", "CASH_REGISTER_DELETED")
	enterMovement(t, client, cash.ID, map[string]any{"paid_on": "2026-03-05", "amount": "50"})
	from := client.From("/bank")
	submit(t, from, http.MethodDelete, "/bank/cash-registers/"+itoa(cash.ID), nil).AssertRedirectBackWithErrors("currency")
	bank := newBankAccount(client, "CZK")
	assertFlashedError(submit(t, from, http.MethodDelete, "/bank/cash-registers/"+itoa(bank.ID), nil), "NOT_A_CASH_ACCOUNT")
	client.AssertDatabaseCount("bank_accounts", 2)
}

func TestAnAccountsPairingAndActivityChangeOneFieldAtATime(t *testing.T) {
	client, _ := ownerClient(t)
	main := newBankAccount(client, "CZK")
	path := "/bank/accounts/" + itoa(main.ID)

	onLedger(t, client, http.MethodPatch, main.ID, "", map[string]any{"expense_pairing": true}, "LEDGER_ACCOUNT_SAVED").
		AssertProp("ledgerAccount.expense_pairing", true).AssertProp("ledgerAccount.pairing", true).AssertProp("ledgerAccount.payment_adjustment", false)
	onLedger(t, client, http.MethodPatch, main.ID, "", map[string]any{"payment_adjustment": true, "pairing": false, "balance_visibility": "owner"}, "LEDGER_ACCOUNT_SAVED").
		AssertProp("ledgerAccount.expense_pairing", true).AssertProp("ledgerAccount.pairing", false).AssertProp("ledgerAccount.balance_visibility", "owner").
		AssertProp("ledgerAccount.name", "Fio CZK")
	submit(t, client.From(path), http.MethodPatch, path, map[string]any{"balance_visibility": "all", "name": ""}).AssertRedirectBackWithErrors("balance_visibility", "name")
	submit(t, client.From(path), http.MethodPatch, path, map[string]any{"active": false}).AssertRedirectBackWithErrors("active")

	spare := newBankAccount(client, "CZK")
	onLedger(t, client, http.MethodPatch, spare.ID, "", map[string]any{"active": false}, "LEDGER_ACCOUNT_SAVED").AssertProp("ledgerAccount.active", false)
	client.Get("/settings/bank-accounts").AssertProp("bankAccounts.0.id", main.ID).AssertPropCount("bankAccounts", 1)
	onLedger(t, client, http.MethodPatch, main.ID, "", map[string]any{"currency": "EUR", "initial_balance": "10"}, "LEDGER_ACCOUNT_SAVED").
		AssertProp("ledgerAccount.currency", "EUR").AssertProp("ledgerAccount.balance", "10.00")
}

func TestAnAccountWithPaymentsKeepsItsCurrencyAndCannotBeDeleted(t *testing.T) {
	client, _ := ownerClient(t)
	main := newBankAccount(client, "CZK")
	used := newBankAccount(client, "CZK")
	enterMovement(t, client, used.ID, map[string]any{"paid_on": "2026-03-05", "amount": "100"})
	settings, ledger := client.From("/settings/bank-accounts"), "/bank/accounts/"+itoa(used.ID)

	submit(t, settings, http.MethodPut, "/settings/bank-accounts/"+itoa(used.ID), map[string]any{"name": "Fio", "currency": "EUR"}).AssertRedirectBackWithErrors("currency")
	submit(t, client.From(ledger), http.MethodPatch, ledger, map[string]any{"currency": "EUR"}).AssertRedirectBackWithErrors("currency")
	submit(t, client, http.MethodPut, "/settings/bank-accounts/"+itoa(used.ID), map[string]any{"name": "Fio hlavní", "currency": "CZK"}).AssertRedirect("/settings/bank-accounts")
	assertFlashedError(submit(t, settings, http.MethodDelete, "/settings/bank-accounts/"+itoa(used.ID), nil), "BANK_ACCOUNT_IN_USE")

	buyer := asseco(t, client)
	spare := newBankAccount(client, "CZK")
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"bank_account_id": spare.ID}))
	assertFlashedError(submit(t, settings, http.MethodDelete, "/settings/bank-accounts/"+itoa(spare.ID), nil), "BANK_ACCOUNT_IN_USE")
	if got := ledgerOf(client, spare.ID).Account; got.Deletable || got.CurrencyLocked {
		t.Fatalf("an account on an invoice: %+v", got)
	}
	if got := ledgerOf(client, main.ID).Account; got.Deletable {
		t.Fatalf("the default account is deletable: %+v", got)
	}
	fresh := newBankAccount(client, "EUR")
	flags := map[int64]string{}
	for _, a := range client.Get("/settings/bank-accounts").AssertOK().AssertInertia("BankAccounts/Index").Prop[[]map[string]any]("bankAccounts") {
		flags[int64(a["id"].(float64))] = fmt.Sprint(a["currency_locked"], a["deletable"])
		if _, leaked := a["balance"]; leaked {
			t.Fatalf("the settings list shows a balance: %v", a)
		}
	}
	if flags[main.ID] != "false false" || flags[used.ID] != "true false" || flags[spare.ID] != "false false" || flags[fresh.ID] != "false true" {
		t.Fatalf("flags %v", flags)
	}
	stranger(client).Get("/settings/bank-accounts").AssertOK().AssertProp("bankAccounts", []any{})
}

func TestAnotherAccountsBankIsHidden(t *testing.T) {
	client, _ := ownerClient(t)
	foreign := stranger(client)
	alien := cashRegister(t, foreign)
	alienMovement := enterMovement(t, foreign, alien.ID, map[string]any{"paid_on": "2026-03-05", "amount": "50"})
	mine := cashRegister(t, client)
	if mine.ID == alien.ID {
		t.Fatal("one cash register for two accounts")
	}

	accounts, movement := "/bank/accounts/"+itoa(alien.ID), "/bank/movements/"+itoa(alienMovement.ID)
	assertErrorPage(client.Get(accounts), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPatch, accounts, map[string]any{"name": "Převzatá"}), http.StatusNotFound)
	client.Get(accounts + "/export").AssertNotFound()
	assertErrorPage(submit(t, client, http.MethodPost, accounts+"/movements", map[string]any{"paid_on": "2026-03-05", "amount": "1"}), http.StatusNotFound)
	assertErrorPage(client.From(accounts).Upload(accounts+"/statements", nil, gpcFile("x.gpc", gpc(gpcLine{amount: 42, vs: "1"}))), http.StatusNotFound)
	assertErrorPage(client.From(accounts).Upload(accounts+"/statement-previews", nil, gpcFile("x.gpc", gpc(gpcLine{amount: 42, vs: "1"}))), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, "/bank/cash-registers/"+itoa(alien.ID), nil), http.StatusNotFound)
	assertErrorPage(client.Get(movement), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPut, movement, map[string]any{"paid_on": "2026-03-05", "amount": "1"}), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, movement, nil), http.StatusNotFound)
	mineInvoice := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	assertErrorPage(submit(t, client, http.MethodPost, movement+"/pairing", map[string]any{"invoice_id": mineInvoice.ID}), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, movement+"/dismissal", nil), http.StatusNotFound)
	bankOverview(client).AssertProp("recent", []any{})
	bankOverview(foreign).AssertProp("recent.0.id", alienMovement.ID).AssertPropCount("recent", 1)
	movementPage(foreign, alienMovement.ID).AssertProp("movement.amount", "50.00").AssertProp("movement.document", nil)
	client.AssertDatabaseMissing("invoice_payments", db.Values{"invoice_id": mineInvoice.ID})
	if got := ledgerOf(foreign, alien.ID).Account; got.Name != "Pokladna" || got.MovementCount != 1 || got.Balance != "50.00" {
		t.Fatalf("another account changed the ledger: %+v", got)
	}
}

func TestTheBankNeedsTheExpensesSection(t *testing.T) {
	client, account := ownerClient(t)
	cash := cashRegister(t, client)

	reader := joined(client, account, models.RoleRead)
	bankOverview(reader)
	assertErrorPage(submit(t, reader, http.MethodPost, "/bank/accounts/"+itoa(cash.ID)+"/movements", map[string]any{"paid_on": "2026-03-05", "amount": "1"}), http.StatusForbidden)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	invoicesOnly := client.ActingAs(&user)
	assertErrorPage(invoicesOnly.Get("/bank"), http.StatusForbidden)
	assertErrorPage(invoicesOnly.Get("/bank/unpaired"), http.StatusForbidden)
}

func TestLedgerExportForAnInternationalCompany(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"country": "DE", "name": "Studio"}).AssertRedirect("/dashboard")
	register := addCashRegister(t, client, map[string]any{"name": "Office", "currency": "EUR"}).Prop[ledgerAccount]("ledgerAccount")
	enterMovement(t, client, register.ID, map[string]any{"paid_on": "2026-03-05", "amount": "250.5", "note": "Rent, March"})
	response := client.Get("/bank/accounts/"+itoa(register.ID)+"/export").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="Office-start-today.csv"`)
	assertContains(t, string(response.Body), "Payment date,Amount,Currency", `250.50,EUR,Transaction,,,,"Rent, March"`)
}
