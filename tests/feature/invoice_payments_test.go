package feature_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func TestConcurrentLockedInvoiceCannotBeCancelled(t *testing.T) {
	c, user := committedClient(t)
	a := memberOf(c, user, models.RoleOwner, "Studio")
	removeCommittedRow(t, c, "accounts", a.ID)
	web := c.ActingAs(&user)
	buyer := asseco(t, web)
	inv := issue(t, web, invoiceForm(buyer.ID, nil))
	ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
	defer cancel()
	err := overlappingWrites(t, ctx, func(ctx context.Context) error {
		return actions.LockInvoice(ctx, a.ID, inv.ID)
	}, func(ctx context.Context) error {
		return actions.CancelInvoice(ctx, a.ID, inv.ID)
	})
	if !hasErrorCode(err, "INVOICE_LOCKED") {
		t.Fatalf("CancelInvoice after LockInvoice: %v", err)
	}
	c.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "status": models.InvoiceOpen, "cancelled_at": nil})
	c.AssertDatabaseHas("events", db.Values{"invoice_id": inv.ID, "name": models.EventInvoiceLocked})
	c.AssertDatabaseMissing("events", db.Values{"invoice_id": inv.ID, "name": models.EventInvoiceCancelled})
}

type paymentsView struct {
	Payments []struct {
		ID int64 `json:"id"`
	} `json:"payments"`
}

func TestAPartialPaymentLeavesTheRestAndTheLastOnePays(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Práce", "1", "1000", "0")}}))

	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "400"}).
		AssertFlash("toast.code", "PAYMENT_RECORDED").AssertFlash("toast.params.amount", "400").
		AssertProp("invoice.status", "open").AssertProp("invoice.paid_amount", "400.00").AssertProp("invoice.remaining", "600.00").
		AssertProp("invoice.paid_percent", 40).AssertProp("invoice.payments.0.payment_reference", "20260001")
	invoiceList(client, "").AssertProp("invoices.data.0.partially_paid", true)

	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-09", "amount": "600"}).
		AssertProp("invoice.status", "paid").AssertProp("invoice.paid_on", "2026-11-09").AssertProp("invoice.remaining", "0.00").
		AssertProp("invoice.actions.unpay", true).AssertProp("invoice.actions.pay", false)
}

func TestThePaidPercentReachesFullOnlyWhenNothingRemains(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	for _, tc := range []struct {
		paid, remaining string
		percent         int
	}{
		{"995", "5.00", 99}, {"999.99", "0.01", 99}, {"994.99", "5.01", 99}, {"4", "996.00", 1}, {"0.01", "999.99", 1},
		{"1000", "0.00", 100}, {"1100", "0.00", 100},
	} {
		inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Práce", "1", "1000", "0")}}))
		onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": tc.paid}).
			AssertProp("invoice.remaining", tc.remaining).AssertProp("invoice.paid_percent", tc.percent)
	}
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Práce", "1", "1000", "0")}}))
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "995"}).AssertProp("invoice.paid_percent", 99)
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-06", "amount": "5"}).
		AssertProp("invoice.status", "paid").AssertProp("invoice.remaining", "0.00").AssertProp("invoice.paid_percent", 100)
	credit := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Vratka", "1", "-1000", "0")}}))
	invoicePage(client, credit.ID).AssertProp("invoice.paid_percent", 0)
}

func TestPayingRecordsTheRemainingAmountToday(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "8.64"})

	onInvoice(t, client, http.MethodPost, inv.ID, "/paid", nil).AssertFlash("toast.code", "INVOICE_PAID").
		AssertProp("invoice.status", "paid").AssertProp("invoice.paid_on", "2026-12-03").AssertProp("invoice.payments.1.amount", "300.00")
	onInvoice(t, client, http.MethodDelete, inv.ID, "/paid", nil).AssertFlash("toast.code", "INVOICE_UNPAID").
		AssertProp("invoice.status", "open").AssertProp("invoice.paid_amount", "0.00").AssertProp("invoice.payments", []any{})
}

func TestMarkingAsPaidOverridesTheAmountAndRemovingAPaymentReopens(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, inv.ID, "/sent", nil).AssertFlash("toast.code", "INVOICE_SENT").AssertProp("invoice.status", "sent")

	paid := onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "300", "mark_as_paid": true}).
		AssertProp("invoice.status", "paid").Prop[paymentsView]("invoice")
	payment := "/payments/" + itoa(paid.Payments[0].ID)
	onInvoice(t, client, http.MethodDelete, inv.ID, payment, nil).AssertFlash("toast.code", "PAYMENT_REMOVED").
		AssertProp("invoice.status", "sent").AssertProp("invoice.paid_on", nil).AssertProp("invoice.paid_amount", "0.00")
	assertErrorPage(submit(t, client, http.MethodDelete, "/invoices/"+itoa(inv.ID)+payment, nil), http.StatusNotFound)
}

func TestPaymentsAreRefusedOnDraftsAndNegativeAmounts(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	draft := issue(t, client, invoiceForm(buyer.ID, map[string]any{"draft": true}))
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	page := client.From("/invoices/" + itoa(inv.ID))

	assertFlashedError(submit(t, client.From("/invoices/"+itoa(draft.ID)), http.MethodPost, "/invoices/"+itoa(draft.ID)+"/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1"}), "DRAFT_CANNOT_BE_PAID")
	submit(t, page, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/payments", map[string]any{"paid_on": "2026-11-05", "amount": "-1"}).
		AssertRedirectBackWithErrors("amount").AssertSessionHasInput("amount", "-1")
	submit(t, page, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/payments", map[string]any{"amount": "1"}).AssertRedirectBackWithErrors("paid_on")
	client.AssertDatabaseCount("invoice_payments", 0)
}

func TestAPaidInvoiceKeepsItsClientButReopensWhenItGrows(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, inv.ID, "/paid", nil)
	submit(t, client, http.MethodPut, "/contacts/"+itoa(buyer.ID), map[string]any{"name": "Nový název", "type": "customer"}).AssertRedirect("/contacts/" + itoa(buyer.ID))

	onInvoice(t, client, http.MethodPut, inv.ID, "", invoiceForm(buyer.ID, nil)).AssertProp("invoice.client.name", "Asseco Central Europe, a.s.").AssertProp("invoice.status", "paid")
	onInvoice(t, client, http.MethodPut, inv.ID, "", invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Víc práce", "1", "500", "0")}})).
		AssertProp("invoice.status", "open").AssertProp("invoice.paid_on", nil)
}

func TestCancellingAndUncollectibleInvoices(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"due_on": "2026-11-04"}))

	onInvoice(t, client, http.MethodPost, inv.ID, "/cancellation", nil).AssertFlash("toast.code", "INVOICE_CANCELLED").
		AssertProp("invoice.status", "cancelled").AssertProp("invoice.actions.undo_cancel", true)
	invoiceList(client, "?filter=cancelled").AssertProp("invoices.total", 1)
	onInvoice(t, client, http.MethodDelete, inv.ID, "/cancellation", nil).AssertFlash("toast.code", "INVOICE_CANCELLATION_UNDONE").
		AssertProp("invoice.status", "open").AssertProp("invoice.cancelled_at", nil)
	onInvoice(t, client, http.MethodPost, inv.ID, "/uncollectible", nil).AssertFlash("toast.code", "INVOICE_UNCOLLECTIBLE").
		AssertProp("invoice.status", "uncollectible").AssertProp("invoice.actions.uncollectible", false)
	onInvoice(t, client, http.MethodDelete, inv.ID, "/uncollectible", nil).AssertFlash("toast.code", "INVOICE_COLLECTIBLE").AssertProp("invoice.status", "open")

	onInvoice(t, client, http.MethodPost, inv.ID, "/lock", nil).AssertFlash("toast.code", "INVOICE_LOCKED").AssertProp("invoice.actions.edit", false)
	assertFlashedError(submit(t, client.From("/invoices/"+itoa(inv.ID)), http.MethodPost, "/invoices/"+itoa(inv.ID)+"/cancellation", nil), "INVOICE_LOCKED").
		AssertInertia("Invoices/Show").AssertProp("invoice.status", "open")
	onInvoice(t, client, http.MethodDelete, inv.ID, "/lock", nil).AssertFlash("toast.code", "INVOICE_UNLOCKED").AssertProp("invoice.locked_at", nil)
}

func TestTheTrashKeepsDeletedInvoicesUntilTheyAreRestoredOrDeletedForGood(t *testing.T) {
	client, account := ownerClient(t)
	inv := client.Create(factories.Invoice.For(account))
	path := "/invoices/" + itoa(inv.ID)
	trashed := "/trashed-invoices/" + itoa(inv.ID)
	page := client.From(path)

	assertFlashedError(submit(t, page, http.MethodPut, trashed, nil), "INVOICE_NOT_DELETED")
	submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/invoices")
	assertFlashedError(submit(t, page, http.MethodPost, path+"/paid", nil), "INVOICE_DELETED")
	assertFlashedError(submit(t, page, http.MethodPost, path+"/lock", nil), "INVOICE_DELETED")
	client.Get("/trashed-invoices").AssertOK().AssertInertia("TrashedInvoices/Index").AssertProp("invoices.total", 1).AssertProp("invoices.data.0.id", inv.ID)
	submit(t, client, http.MethodPut, trashed, nil).AssertRedirect(path).AssertFlash("toast.code", "INVOICE_RESTORED").AssertProp("invoice.deleted_at", nil).
		AssertProp("invoice.status", "open").AssertProp("invoice.locked_at", nil)
	submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/invoices")
	submit(t, client, http.MethodDelete, trashed, nil).AssertRedirect("/trashed-invoices").AssertFlash("toast.code", "INVOICE_DELETED").
		AssertInertia("TrashedInvoices/Index").AssertProp("invoices.total", 0)
	client.AssertDatabaseMissing("invoices", db.Values{"id": inv.ID})
}

func TestADuplicateIsIssuedTodayWithTheNextNumber(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"private_note": "jen pro mě", "payment_reference": "123"}))

	res := submit(t, client, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/duplicates", nil)
	duplicate := res.Prop[int64]("invoice.id")
	if duplicate == inv.ID {
		t.Fatal("the duplicate redirected to the original")
	}
	res.AssertRedirect("/invoices/"+itoa(duplicate)).AssertFlash("toast.code", "INVOICE_DUPLICATED").
		AssertProp("invoice.number", "2026-0002").AssertProp("invoice.issued_on", "2026-12-03").AssertProp("invoice.due_on", "2026-12-17").
		AssertProp("invoice.payment_reference", "20260002").AssertProp("invoice.private_note", nil).AssertProp("invoice.lines.0.name", "Vývoj")
}

func TestOtherAccountsInvoicesCannotBeChanged(t *testing.T) {
	client, account := ownerClient(t)
	inv := client.Create(factories.Invoice.For(account))
	foreign := stranger(client)
	path := "/invoices/" + itoa(inv.ID)

	for _, write := range []struct{ method, path string }{
		{http.MethodPost, "/paid"}, {http.MethodDelete, "/paid"}, {http.MethodPost, "/lock"}, {http.MethodDelete, "/lock"},
		{http.MethodPost, "/sent"}, {http.MethodPost, "/cancellation"}, {http.MethodDelete, "/cancellation"},
		{http.MethodPost, "/uncollectible"}, {http.MethodDelete, "/uncollectible"}, {http.MethodPost, "/duplicates"},
	} {
		assertErrorPage(submit(t, foreign, write.method, path+write.path, nil), http.StatusNotFound)
	}
	assertErrorPage(submit(t, foreign, http.MethodPost, path+"/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1"}), http.StatusNotFound)
	assertErrorPage(submit(t, foreign, http.MethodPut, "/trashed-invoices/"+itoa(inv.ID), nil), http.StatusNotFound)
	assertErrorPage(submit(t, foreign, http.MethodDelete, "/trashed-invoices/"+itoa(inv.ID), nil), http.StatusNotFound)
	client.AssertDatabaseCount("invoice_payments", 0)
	client.AssertDatabaseCount("invoices", 1)
	invoicePage(client, inv.ID).AssertProp("invoice.status", "open").AssertProp("invoice.locked_at", nil)
}

func TestAPaymentShowsTheAccountItWasBookedOnAlsoWhenThatAccountIsInactive(t *testing.T) {
	client, _ := ownerClient(t)
	withBankAccount(client)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	fio := invoicePage(client, inv.ID).Prop[int64]("invoice.bank_account_id")
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "100", "bank_account_id": fio}).
		AssertProp("invoice.payments.0.bank_account_name", "Fio")

	if _, err := db.Table("bank_accounts").WhereEq("id", fio).Update(client.Context(), db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	invoicePage(client, inv.ID).AssertProp("invoice.payments.0.bank_account_id", fio).AssertProp("invoice.payments.0.bank_account_name", "Fio")
}

func TestPaymentKeepsTheCurrencyOfTheInvoicesOwnBankAfterDeactivation(t *testing.T) {
	client, _ := ownerClient(t)
	withBankAccount(client)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"currency": "EUR", "exchange_rate": "25"}))
	bank := invoicePage(client, inv.ID).Prop[int64]("invoice.bank_account_id")
	if _, err := db.Table("bank_accounts").WhereEq("id", bank).Update(client.Context(), db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	accounts := invoicePage(client, inv.ID).Prop[[]paymentAccount]("paymentAccounts")
	assertPaymentAccounts(t, accounts, map[string]bool{"Fio": true})
}

func TestForeignPaymentsUseTheInvoiceBankWhenOmitted(t *testing.T) {
	client, _ := ownerClient(t)
	withBankAccount(client)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "25", "lines": []any{line("Fee", "1", "100", "0")}}))
	bank := invoicePage(client, inv.ID).Prop[int64]("invoice.bank_account_id")
	path := "/invoices/" + itoa(inv.ID)
	form := map[string]any{"paid_on": "2026-11-05", "amount": "100"}
	submit(t, client.From(path), http.MethodPost, path+"/payments", form).AssertRedirectBackWithErrors("account_amount")
	submit(t, client.From(path), http.MethodPost, path+"/paid", nil).AssertRedirectBackWithErrors("account_amount")
	result := bulkDone(t, client, "invoices", map[string]any{"action": "pay", "ids": []int64{inv.ID}})
	if len(result.Done) != 0 || len(result.Skipped) != 1 || result.Skipped[0].Reason != "PAYMENT_ACCOUNT_AMOUNT_REQUIRED" {
		t.Fatalf("bulk result: %+v", result)
	}
	invoicePage(client, inv.ID).AssertProp("invoice.remaining", "100.00").AssertProp("invoice.status", "open")
	client.AssertDatabaseCount("invoice_payments", 0)
	client.AssertDatabaseCount("bank_movements", 0)
	form["account_amount"] = "2503.50"
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", form).AssertProp("invoice.status", "paid")
	client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "amount": "100.00", "bank_account_id": bank, "account_amount": "2503.50"})
	client.AssertDatabaseCount("bank_movements", 1)
	client.AssertDatabaseHas("bank_movements", db.Values{"bank_account_id": bank, "amount": "2503.50"})
}

func TestForeignRefundsDebitTheBankAndAllocateVATOnceAcrossYears(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	withBankAccount(client)
	buyer := asseco(t, client)
	form := func(sign string) map[string]any {
		return map[string]any{"currency": "EUR", "exchange_rate": "24.495", "issued_on": "2026-12-13", "lines": []any{
			line("Development", "3", sign+"33.333", "21"), line("Licence", "1", sign+"0.505", "12"), line("Support", "2", sign+"10.125", "21"),
		}}
	}
	original := issue(t, client, invoiceForm(buyer.ID, form("")))
	correction := form("-")
	correction["document_type"], correction["corrected_invoice_id"], correction["note"] = "correction", original.ID, "Refund"
	credit := issue(t, client, invoiceForm(buyer.ID, correction))
	path := "/invoices/" + itoa(credit.ID)
	bank := invoicePage(client, credit.ID).Prop[int64]("invoice.bank_account_id")
	first := map[string]any{"paid_on": "2026-12-13", "amount": "-100", "account_amount": "-2449.50"}
	onInvoice(t, client, http.MethodPost, credit.ID, "/payments", first).AssertProp("invoice.remaining", "-46.07")
	client.AssertDatabaseHas("bank_movements", db.Values{"bank_account_id": bank, "amount": "-2449.50"})
	for _, bad := range []string{"0", "1128.48"} {
		submit(t, client.From(path), http.MethodPost, path+"/payments", map[string]any{"paid_on": "2027-01-02", "amount": "-46.07", "account_amount": bad}).AssertRedirectBackWithErrors("account_amount")
	}
	client.AssertDatabaseCount("bank_movements", 1)
	onInvoice(t, client, http.MethodPost, credit.ID, "/payments", map[string]any{"paid_on": "2027-01-02", "amount": "-46.07", "account_amount": "-1128.48"}).AssertProp("invoice.status", "paid")
	client.AssertDatabaseHas("bank_movements", db.Values{"bank_account_id": bank, "amount": "-1128.48"})
	client.TravelTo(day(t, "2027-01-03"))
	for _, tc := range []struct{ year, net, vat, gross string }{{"2026", "-1829.44", "-620.06", "-2449.50"}, {"2027", "-1128.48", "0.00", "-1128.48"}} {
		for _, col := range []struct{ basis, want string }{{"paid&vat=without_vat", tc.net}, {"paid&vat=vat_only", tc.vat}, {"cashflow", tc.gross}} {
			reportPage(client, "?year="+tc.year+"&basis="+col.basis).AssertProp("report.totals.income", col.want)
		}
	}
}

func TestPaymentConversionUsesTheFixingForThePaymentDate(t *testing.T) {
	const endpoint = "https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/daily.txt?date="
	for _, tc := range []struct{ day, want string }{
		{"2026-12-13", "3577.98"},
		{"2024-10-07", "3702.14"},
		{"2024-10-05", "3697.32"},
	} {
		t.Run(tc.day, func(t *testing.T) {
			client, _ := ownerClient(t)
			client.TravelTo(day(t, "2026-12-13"))
			bank := addBankAccount(t, client, map[string]any{"name": "Fio", "currency": "EUR"})
			inv := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"bank_account_id": bank.ID, "currency": "EUR", "exchange_rate": "25.03", "issued_on": "2024-10-07", "lines": []any{line("Fee", "1", "146.07", "0")}}))
			fx := httpclienttest.New(client).
				Respond(endpoint+"13.12.2026", httpclienttest.Text("11 Dec 2026 #240\nCountry|Currency|Amount|Code|Rate\nEMU|euro|1|EUR|24.495\n")).
				Respond(endpoint+"07.10.2024", httpclienttest.Text("07 Oct 2024 #194\nCountry|Currency|Amount|Code|Rate\nEMU|euro|1|EUR|25.345\n")).
				Respond(endpoint+"05.10.2024", httpclienttest.Text("04 Oct 2024 #193\nCountry|Currency|Amount|Code|Rate\nEMU|euro|1|EUR|25.312\n")).PreventStrayRequests()
			onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": tc.day, "amount": "146.07"}).AssertProp("invoice.status", "paid")
			client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "local_amount": tc.want})
			client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "exchange_rate": "25.03", "total_local": "3656.13"})
			client.AssertDatabaseHas("bank_movements", db.Values{"bank_account_id": bank.ID, "amount": "146.07"})
			fx.AssertSentCount(1)
		})
	}
}

func TestAPaymentIsNotConvertedAtARateFromAnotherDate(t *testing.T) {
	const endpoint = "https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/daily.txt?date="
	for _, tc := range []struct {
		name, day, code string
		answer          httpclienttest.Answer
	}{
		{"timeout", "2024-10-07", "EXCHANGE_RATE_UNAVAILABLE", httpclienttest.FailedConnection()},
		{"server error", "2024-10-07", "EXCHANGE_RATE_UNAVAILABLE", httpclienttest.Status(http.StatusServiceUnavailable)},
		{"future", "2027-03-15", "PAYMENT_LOCAL_AMOUNT_REQUIRED", httpclienttest.Text("")},
		{"no fixing", "1990-01-01", "PAYMENT_LOCAL_AMOUNT_REQUIRED", httpclienttest.Text("")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := ownerClient(t)
			client.TravelTo(day(t, "2026-12-13"))
			bank := addBankAccount(t, client, map[string]any{"name": "Fio", "currency": "EUR"})
			inv := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"bank_account_id": bank.ID, "currency": "EUR", "exchange_rate": "25.03", "issued_on": "2024-10-07", "lines": []any{line("Fee", "1", "146.07", "0")}}))
			fx := httpclienttest.New(client).Respond(endpoint+day(t, tc.day).Format("02.01.2006"), tc.answer).PreventStrayRequests()
			path := "/invoices/" + itoa(inv.ID)
			assertFlashedError(submit(t, client.From(path), http.MethodPost, path+"/payments", map[string]any{"paid_on": tc.day, "amount": "146.07"}), tc.code)
			client.AssertDatabaseCount("invoice_payments", 0)
			client.AssertDatabaseCount("bank_movements", 0)
			client.AssertDatabaseMissing("events", db.Values{"invoice_id": inv.ID, "name": models.EventInvoicePaid})
			invoicePage(client, inv.ID).AssertProp("invoice.status", "open").AssertProp("invoice.paid_amount", "0.00")
			if tc.name == "future" {
				fx.AssertSentCount(0)
			} else {
				fx.AssertSentCount(1)
			}

			onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": tc.day, "amount": "146.07", "local_amount": "3700"}).AssertProp("invoice.status", "paid")
			client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "local_amount": "3700.00"})
		})
	}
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

func TestCountriesWithoutDailyFixingsConvertPaymentsAtTheDocumentRate(t *testing.T) {
	for _, tc := range []struct{ country, currency, rate, want string }{{"FR", "USD", "0.92", "92.00"}, {"US", "EUR", "1.085", "108.50"}} {
		t.Run(tc.country, func(t *testing.T) {
			client, company := ownerClient(t)
			companyIn(t, client, company, tc.country)
			fx := httpclienttest.New(client).PreventStrayRequests()
			buyer := addContact(t, client, map[string]any{"name": "Payer", "country": tc.country})
			inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": tc.currency, "exchange_rate": tc.rate, "issued_on": "2024-10-07", "lines": []any{line("Fee", "1", "100", "0")}}))
			onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2024-10-07", "amount": "100"}).AssertProp("invoice.status", "paid")
			client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "local_amount": tc.want})
			fx.AssertNothingSent()
		})
	}
}

func TestARefundWithoutAQuoteUsesTheDocumentRateUnlessOverridden(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	bank := addBankAccount(t, client, map[string]any{"name": "Lek", "currency": "ALL"})
	buyer := asseco(t, client)
	form := map[string]any{"bank_account_id": bank.ID, "currency": "ALL", "exchange_rate": "0.25", "issued_on": "2026-12-13", "lines": []any{line("Fee", "1", "146.07", "0")}}
	fx := httpclienttest.New(client).Respond("https://www.cnb.cz/*", httpclienttest.Text("11 Dec 2026 #240\nCountry|Currency|Amount|Code|Rate\nEMU|euro|1|EUR|24.495\n")).PreventStrayRequests()
	inv := issue(t, client, invoiceForm(buyer.ID, form))
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-12-13", "amount": "146.07"}).AssertProp("invoice.payments.0.local_amount", "36.52")
	correction := invoiceForm(buyer.ID, form)
	correction["document_type"], correction["corrected_invoice_id"], correction["note"] = "correction", inv.ID, "Refund"
	correction["lines"] = []any{line("Fee", "1", "-146.07", "0")}
	credit := issue(t, client, correction)
	first := onInvoice(t, client, http.MethodPost, credit.ID, "/payments", map[string]any{"paid_on": "2026-12-13", "amount": "-100"}).AssertProp("invoice.payments.0.local_amount", "-25.00").Prop[paymentsView]("invoice")
	onInvoice(t, client, http.MethodPost, credit.ID, "/payments", map[string]any{"paid_on": "2026-12-13", "amount": "-46.07", "local_amount": "-11.90"}).AssertProp("invoice.status", "paid")
	client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": credit.ID, "amount": "-46.07", "local_amount": "-11.90"})
	onInvoice(t, client, http.MethodDelete, credit.ID, "/payments/"+itoa(first.Payments[0].ID), nil).
		AssertProp("invoice.status", "open").AssertProp("invoice.paid_on", nil).AssertProp("invoice.remaining", "-100.00")
	onInvoice(t, client, http.MethodPost, credit.ID, "/payments", map[string]any{"paid_on": "2026-12-13", "amount": "-100", "local_amount": "-25"}).AssertProp("invoice.status", "paid")
	fx.AssertSentCount(2)
}

func TestEditCancelledPaidInvoice(t *testing.T) {
	for _, price := range []string{"100", "150", "80"} {
		t.Run(price, func(t *testing.T) {
			s := newInvoicesAPI(t)
			i := s.create(t, map[string]any{"lines": []any{line("Work", "1", "100", "0")}})
			s.api.PostJSON(s.on(i.ID, "/paid"), nil).AssertOK()
			cancel := s.on(i.ID, "/cancellation")
			s.api.PostJSON(cancel, nil).AssertOK().AssertJSONPath("status", "cancelled")
			r := s.api.PatchJSON(s.on(i.ID, ""), map[string]any{"lines": []any{line("Work", "1", price, "0")}})
			r.AssertOK().AssertJSONPath("status", "cancelled")
			restored := s.api.Delete(cancel).AssertOK()
			if price == "150" {
				restored.AssertJSONPath("remaining", "50.00").AssertJSONPath("status", "open").AssertJSONPath("paid_on", nil)
			} else {
				restored.AssertJSONPath("status", "paid")
			}
		})
	}
}

func TestRestoringAChangedRefundRechecksItsPaidAmount(t *testing.T) {
	for _, tc := range []struct{ price, status string }{{"150", "open"}, {"80", "paid"}} {
		t.Run(tc.price, func(t *testing.T) {
			s := newInvoicesAPI(t)
			becomeVatPayer(t, s.web)
			i := s.create(t, map[string]any{"lines": []any{line("Product", "1", "100", "0")}})
			c := s.create(t, map[string]any{"document_type": "correction", "corrected_invoice_id": i.ID, "note": "Refund", "lines": []any{line("Product", "-1", "100", "0")}})
			s.api.PostJSON(s.on(c.ID, "/paid"), nil).AssertOK()
			cancel := s.on(c.ID, "/cancellation")
			s.api.PostJSON(cancel, nil).AssertOK()
			s.api.PatchJSON(s.on(c.ID, ""), map[string]any{"lines": []any{line("Product", "-1", tc.price, "0")}}).AssertOK().AssertJSONPath("status", "cancelled")
			s.api.Delete(cancel).AssertOK().AssertJSONPath("status", tc.status).AssertJSONPath("paid_amount", "-100.00")
		})
	}
}
func TestRefundRejectsAnIncomingPayment(t *testing.T) {
	s := newInvoicesAPI(t)
	c := s.web
	b := asseco(t, c)
	p := proforma(t, c, b, "none", []any{line("Deposit", "1", "120", "0")})
	onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "120"})
	i := issue(t, c, invoiceForm(b.ID, map[string]any{"proforma_id": p.ID, "issued_on": "2024-10-31", "lines": []any{line("Work", "1", "100", "0")}}))
	bank := newBankAccount(c, "CZK")
	path := s.on(i.ID, "/payments")
	for _, amount := range []string{"20", "0"} {
		assertAPIError(s.api.PostJSON(path, map[string]any{"paid_on": "2024-11-01", "amount": amount, "bank_account_id": bank.ID}), 400, "PAYMENT_AMOUNT_INVALID")
	}
	if got := ledgerOf(c, bank.ID).Account.MovementCount; got != 0 {
		t.Fatalf("movements after refusal: %d", got)
	}
	s.api.Get(s.on(i.ID, "")).AssertOK().AssertJSONPath("remaining", "-20.00").AssertJSONCount("payments", 0)

	paid := s.api.PostJSON(path, map[string]any{"amount": "-20", "bank_account_id": bank.ID}).AssertCreated().JSON[paymentsView]()
	if got := ledgerOf(c, bank.ID).Account.Balance; got != "-20.00" {
		t.Fatalf("refund balance: %s", got)
	}
	s.api.Delete(path + "/" + itoa(paid.Payments[0].ID)).AssertNoContent()
	if got := ledgerOf(c, bank.ID).Account.Balance; got != "0.00" {
		t.Fatalf("reversed balance: %s", got)
	}
	s.api.Get(s.on(i.ID, "")).AssertOK().AssertJSONPath("remaining", "-20.00")
}

func TestAnOpenInvoiceWithNoBalanceRejectsMoreMoney(t *testing.T) {
	s := newInvoicesAPI(t)
	i := s.create(t, map[string]any{"lines": []any{line("Product", "1", "100", "0")}})
	path := s.on(i.ID, "/payments")
	s.api.PostJSON(path, map[string]any{"amount": "100", "mark_as_paid": false}).AssertCreated()
	assertAPIError(s.api.PostJSON(path, map[string]any{"amount": "10"}), 400, "PAYMENT_AMOUNT_INVALID")
	s.api.Get(s.on(i.ID, "")).AssertOK().AssertJSONPath("remaining", "0.00").AssertJSONCount("payments", 1)
}
