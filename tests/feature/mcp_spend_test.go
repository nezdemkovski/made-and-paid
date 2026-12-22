package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
)

func TestMCPSpendReadsRequireExpenseAccess(t *testing.T) {
	o := newAPIOwner(t)
	_, reader := mcpMember(t, o, models.RoleRead, models.SectionInvoices)
	catalog := mcpRequest(t, reader, "tools/list", map[string]any{}).AssertOK()
	for _, tool := range []string{"list_expenses", "get_expense", "list_recurring_expenses", "get_recurring_expense", "list_inbox_files", "list_ledger_accounts", "get_ledger_account", "list_bank_movements", "get_bank_movement"} {
		catalog.AssertDontSee(tool)
		mcpCall(t, reader, tool, map[string]any{}).AssertJSONPath("error.code", -32602).AssertJSONMissingPath("result")
	}
}

func TestMCPSpendSummarizesIssuedExpensesAndRecurringTermsWithoutPrivateNotes(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-11-20"))
	api := apiAs(t, o, &o.user)
	supplier := apiContact(o, "Atlas")
	e := apiRecord(t, api, o.account, expenseForm(supplier.ID, map[string]any{"due_on": "2026-11-10", "private_note": "hidden-spend-note"}))
	api.PostJSON(accountPath(o.account, "/expenses/"+itoa(e.ID)+"/payments"), map[string]any{"paid_on": "2026-11-11", "amount": "200"}).AssertCreated()
	draft := o.guest.Create(factories.Expense.For(&o.account), func(e *models.Expense) { e.Draft = true })
	_, foreign := strangerWithAccount(o.guest.NewBrowser())
	other := o.guest.Create(factories.Expense.For(&foreign))
	otherSchedule := o.guest.Create(factories.ExpenseGenerator.For(&foreign))
	_, reader := mcpMember(t, o, models.RoleRead, models.SectionExpenses)
	mcpCall(t, reader, "list_expenses", map[string]any{"status": "overdue"}).
		AssertJSONCount("result.structuredContent.items", 1).AssertJSONPath("result.structuredContent.items.0.id", e.ID).
		AssertJSONPath("result.structuredContent.items.0.supplier_name", "Atlas").AssertJSONPath("result.structuredContent.items.0.display_status", "overdue").
		AssertDontSee("hidden-spend-note")
	mcpCall(t, reader, "list_expenses", map[string]any{"number": "hidden-spend-note"}).AssertJSONCount("result.structuredContent.items", 0)
	mcpCall(t, reader, "get_expense", map[string]any{"id": e.ID}).
		AssertJSONPath("result.structuredContent.total", "1000.00").AssertJSONPath("result.structuredContent.remaining", "800.00").
		AssertJSONPath("result.structuredContent.payments.items.0.paid_on", "2026-11-11").AssertJSONPath("result.structuredContent.payments.items.0.amount", "200.00").
		AssertDontSee("hidden-spend-note").AssertDontSee("bank_account_number")
	for _, id := range []int64{draft.ID, other.ID} {
		mcpCall(t, reader, "get_expense", map[string]any{"id": id}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "EXPENSE_NOT_FOUND")
	}
	schedule := idOfJSON(api.PostJSON(accountPath(o.account, "/expense-generators"), expenseGeneratorForm(supplier.ID, nil)).AssertCreated())
	mcpCall(t, reader, "list_recurring_expenses", map[string]any{}).
		AssertJSONCount("result.structuredContent.items", 1).AssertJSONPath("result.structuredContent.items.0.id", schedule)
	mcpCall(t, reader, "get_recurring_expense", map[string]any{"id": schedule}).
		AssertJSONPath("result.structuredContent.next_occurrence_on", "2026-12-03").AssertJSONPath("result.structuredContent.total", "15000.00").AssertDontSee("iban")
	mcpCall(t, reader, "get_recurring_expense", map[string]any{"id": otherSchedule.ID}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "EXPENSE_GENERATOR_NOT_FOUND")
}

func TestMCPSpendInboxOnlyExposesMetadata(t *testing.T) {
	o := newAPIInboxOwner(t)
	rest := apiAs(t, o, &o.user)
	api := mcpClient(t, o.web, o.account)
	files := accountPath(o.account, "/inbox/files")
	file := rest.PostJSON(files, map[string]any{"attachment": dataURL("application/pdf", pdf), "filename": "receipt.pdf"}).AssertCreated().JSON[inboxFileView]()
	rest.PatchJSON(files+"/"+itoa(file.ID), map[string]any{"note": "hidden-inbox-note"}).AssertOK()
	mcpCall(t, api, "list_inbox_files", map[string]any{}).AssertJSONCount("result.structuredContent.items", 1).
		AssertJSONPath("result.structuredContent.items.0.name", "receipt.pdf").AssertJSONPath("result.structuredContent.items.0.status", "new").
		AssertDontSee("hidden-inbox-note").AssertDontSee(storedFile(t, o.guest, file.ID).Path).AssertDontSee("%PDF")
}

func TestMCPSpendLedgerLimitsDocumentLinksAndFiltersUnpairedImports(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-12-05"))
	bank := newBankAccount(o.web, "CZK")
	buyer := asseco(t, o.web)
	inv := issue(t, o.web, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Service", "1", "1210", "0")}}))
	imported(t, o.web, bank.ID, "statement.gpc", gpc(
		gpcLine{amount: 1210, vs: *inv.PaymentReference, name: "Secret payer"},
		gpcLine{amount: 500, vs: "9876543", name: "Unknown"},
	), nil)
	owner := mcpClient(t, o.web, o.account)
	_, reader := mcpMember(t, o, models.RoleRead, models.SectionExpenses)
	mcpCall(t, reader, "list_ledger_accounts", map[string]any{}).AssertJSONFragment(map[string]any{"id": bank.ID, "balance": "1710.00"}).AssertDontSee("iban")
	mcpCall(t, reader, "get_ledger_account", map[string]any{"id": bank.ID}).AssertJSONPath("result.structuredContent.movement_count", 2).AssertJSONPath("result.structuredContent.currency", "CZK")
	mcpCall(t, reader, "list_bank_movements", map[string]any{"bank_account_id": bank.ID, "unpaired_only": true}).
		AssertJSONCount("result.structuredContent.items", 1).AssertJSONPath("result.structuredContent.items.0.amount", "500.00").
		AssertJSONPath("result.structuredContent.items.0.unpaired", true).AssertDontSee("9876543")
	var id int64
	for _, m := range ledgerOf(o.web, bank.ID).Movements {
		if m.Document != nil {
			id = m.ID
		}
	}
	if id == 0 {
		t.Fatal("expected a paired invoice payment")
	}
	mcpCall(t, reader, "get_bank_movement", map[string]any{"id": id}).AssertJSONPath("result.structuredContent.amount", "1210.00").
		AssertJSONMissingPath("result.structuredContent.document").AssertDontSee(*inv.Number).AssertDontSee("Secret payer")
	mcpCall(t, owner, "get_bank_movement", map[string]any{"id": id}).AssertJSONPath("result.structuredContent.document.id", inv.ID)
	other, _ := strangerWithAccount(o.guest.NewBrowser())
	foreign := newBankAccount(other, "CZK")
	movement := enterMovement(t, other, foreign.ID, map[string]any{"amount": "15", "paid_on": "2026-12-01"})
	mcpCall(t, owner, "get_bank_movement", map[string]any{"id": movement.ID}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "MOVEMENT_NOT_FOUND")
	mcpCall(t, owner, "get_ledger_account", map[string]any{"id": foreign.ID}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "BANK_ACCOUNT_NOT_FOUND")
	mcpCall(t, owner, "list_bank_movements", map[string]any{"bank_account_id": foreign.ID}).AssertJSONCount("result.structuredContent.items", 0)
}

func TestMCPSpendUsesTheExpenseCurrencyOutsideCzechia(t *testing.T) {
	for _, tc := range []struct{ country, currency string }{{"DE", "EUR"}, {"US", "USD"}} {
		t.Run(tc.country, func(t *testing.T) {
			o := newAPIOwner(t)
			o.guest.TravelTo(day(t, "2026-11-20"))
			companyIn(t, o.web, o.account, tc.country)
			rest := apiAs(t, o, &o.user)
			api := mcpClient(t, o.web, o.account)
			supplier := apiContact(o, "Atlas")
			e := apiRecord(t, rest, o.account, expenseForm(supplier.ID, map[string]any{"currency": tc.currency, "lines": []any{line("Paper", "1", "13.17", "0")}}))
			mcpCall(t, api, "get_expense", map[string]any{"id": e.ID}).AssertJSONPath("result.structuredContent.currency", tc.currency).AssertJSONPath("result.structuredContent.remaining", "13.17").AssertJSONCount("result.structuredContent.payments.items", 0)
		})
	}
}
