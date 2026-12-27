package feature_test

import (
	"maps"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mcpscope"
	"app/models"
)

func TestMCPExpenseWritePreviewAndPayment(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-11-20"))
	api := mcpClient(t, o.web, o.account)
	bank := newBankAccount(o.web, "CZK")
	supplier := apiContact(o, "Atlas")
	input := expenseForm(supplier.ID, map[string]any{"vat_price_mode": "without_vat", "lines": []any{line("Service", "1", "100", "21")}})
	mcpCall(t, api, "preview_expense", input).AssertJSONPath("result.structuredContent.total", "121.00").AssertJSONPath("result.structuredContent.vat_total", "21.00")
	o.guest.AssertDatabaseCount("expenses", 0)
	id := mcpResult(mcpConfirmed(t, api, o.web, "create_expense", input).AssertJSONMissingPath("result.isError")).ID
	o.guest.AssertDatabaseHas("events", db.Values{"expense_id": id, "name": models.EventExpenseCreated})
	mcpConfirmed(t, api, o.web, "update_expense", map[string]any{"expense_id": id, "original_number": "ABC-123"}).AssertJSONPath("result.structuredContent.id", id)
	o.guest.AssertDatabaseHas("expenses", db.Values{"id": id, "original_number": "ABC-123", "total": "121.00"})
	o.guest.AssertDatabaseHas("events", db.Values{"expense_id": id, "name": models.EventExpenseUpdated})
	payment := map[string]any{"expense_id": id, "amount": "21", "bank_account_id": bank.ID, "paid_on": "2026-11-03"}
	paymentID := mcpResult(mcpConfirmed(t, api, o.web, "record_expense_payment", payment).AssertJSONMissingPath("result.isError")).ID
	o.guest.AssertDatabaseHas("expense_payments", db.Values{"id": paymentID, "expense_id": id, "amount": "21.00"})
	o.guest.AssertDatabaseHas("events", db.Values{"expense_id": id, "name": models.EventExpensePaymentAdded})
	mcpCall(t, api, "get_expense", map[string]any{"id": id}).AssertJSONPath("result.structuredContent.remaining", "100.00")
}

func TestMCPExpenseWriteRecurringTermsAndSchedule(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-11-20"))
	api := mcpClient(t, o.web, o.account)
	input := expenseGeneratorForm(apiContact(o, "Atlas").ID, nil)
	id := mcpResult(mcpConfirmed(t, api, o.web, "save_recurring_expense", input).AssertJSONMissingPath("result.isError")).ID
	mcpConfirmed(t, api, o.web, "save_recurring_expense", map[string]any{"expense_generator_id": id, "name": "Office"}).AssertJSONPath("result.structuredContent.id", id)
	mcpConfirmed(t, api, o.web, "set_recurring_expense_schedule", map[string]any{"expense_generator_id": id, "active": false}).AssertJSONPath("result.structuredContent.id", id)
	o.guest.AssertDatabaseHas("expense_generators", db.Values{"id": id, "active": false, "name": "Office"})
	mcpConfirmed(t, api, o.web, "set_recurring_expense_schedule", map[string]any{"expense_generator_id": id, "active": true, "next_occurrence_on": "2026-12-10"}).AssertJSONPath("result.structuredContent.id", id)
	mcpCall(t, api, "get_recurring_expense", map[string]any{"id": id}).AssertJSONPath("result.structuredContent.next_occurrence_on", "2026-12-10").AssertJSONPath("result.structuredContent.total", "15000.00")
}

func TestMCPExpenseTagsRejectBlankEntriesAndClearOnlyWhenRequested(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-11-20"))
	api := mcpClient(t, o.web, o.account)
	supplier := apiContact(o, "Atlas")
	for _, tc := range []struct {
		name, table, idField, otherField string
		create, update                   mcpscope.Tool
		form                             func(int64, map[string]any) map[string]any
		details                          func(int64) *webtest.Response
		tagsPath, firstTagPath           string
	}{
		{
			name: "expense", table: "expenses", idField: "expense_id", otherField: "description",
			create: mcpscope.CreateExpense, update: mcpscope.UpdateExpense, form: expenseForm,
			details:  func(id int64) *webtest.Response { return expensePage(o.web, id) },
			tagsPath: "expense.tags", firstTagPath: "expense.tags.0.name",
		},
		{
			name: "recurring expense", table: "expense_generators", idField: "expense_generator_id", otherField: "name",
			create: mcpscope.SaveRecurringExpense, update: mcpscope.SaveRecurringExpense, form: expenseGeneratorForm,
			details:  func(id int64) *webtest.Response { return expenseGeneratorPage(o.web, id) },
			tagsPath: "generator.tags", firstTagPath: "generator.tags.0",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			valid := tc.form(supplier.ID, map[string]any{"tags": []string{" Kept "}})
			invalid := maps.Clone(valid)
			invalid["tags"] = []string{"New", " 	 "}
			mcpWrite(t, api, tc.create, invalid).AssertJSONPath("result.isError", true).
				AssertJSONPath("result.content.0.text", "Invalid field: tags.1. Correct the value. Use a new request_id for changed input.")
			o.guest.AssertDatabaseCount(tc.table, 0)
			id := mcpResult(mcpWrite(t, api, tc.create, valid).AssertJSONMissingPath("result.isError")).ID
			tc.details(id).AssertPropCount(tc.tagsPath, 1).AssertProp(tc.firstTagPath, "Kept")

			patch := map[string]any{tc.idField: id, tc.otherField: "Updated"}
			mcpWrite(t, api, tc.update, patch).AssertJSONPath("result.structuredContent.id", id)
			tc.details(id).AssertPropCount(tc.tagsPath, 1).AssertProp(tc.firstTagPath, "Kept")

			patch[tc.otherField] = "Rejected"
			patch["tags"] = []string{" "}
			mcpWrite(t, api, tc.update, patch).AssertJSONPath("result.isError", true).
				AssertJSONPath("result.content.0.text", "Invalid field: tags.0. Correct the value. Use a new request_id for changed input.")
			tc.details(id).AssertPropCount(tc.tagsPath, 1).AssertProp(tc.firstTagPath, "Kept")
			o.guest.AssertDatabaseHas(tc.table, db.Values{"id": id, tc.otherField: "Updated"})

			patch["tags"] = []string{}
			mcpWrite(t, api, tc.update, patch).AssertJSONPath("result.structuredContent.id", id)
			tc.details(id).AssertPropCount(tc.tagsPath, 0)
		})
	}
}

func TestMCPExpenseWriteInbox(t *testing.T) {
	o := newAPIInboxOwner(t)
	rest := apiAs(t, o, &o.user)
	api := mcpClient(t, o.web, o.account)
	file := rest.PostJSON(accountPath(o.account, "/inbox/files"), map[string]any{"attachment": dataURL("application/pdf", pdf), "filename": "receipt.pdf"}).AssertCreated().JSON[inboxFileView]()
	e := apiRecord(t, rest, o.account, expenseForm(apiContact(o, "Atlas").ID, nil))
	note := map[string]any{"file_id": file.ID, "note": "Read first"}
	mcpConfirmed(t, api, o.web, "update_inbox_note", note).AssertJSONPath("result.structuredContent.id", file.ID)
	o.guest.AssertDatabaseHas("files", db.Values{"id": file.ID, "inbox_note": "Read first"})
	note["note"] = ""
	mcpConfirmed(t, api, o.web, "update_inbox_note", note).AssertJSONPath("result.structuredContent.id", file.ID)
	o.guest.AssertDatabaseHas("files", db.Values{"id": file.ID, "inbox_note": nil})
	mcpConfirmed(t, api, o.web, "attach_inbox_file_to_expense", map[string]any{"file_id": file.ID, "expense_id": e.ID}).AssertJSONPath("result.structuredContent.id", file.ID)
	o.guest.AssertDatabaseHas("files", db.Values{"id": file.ID, "expense_id": e.ID})
	note["note"] = "Too late"
	mcpConfirmed(t, api, o.web, "update_inbox_note", note).AssertJSONPath("result.isError", true).
		AssertJSONPath("result.content.0.text", "INBOX_FILE_NOT_FOUND")
	o.guest.AssertDatabaseHas("files", db.Values{"id": file.ID, "expense_id": e.ID, "inbox_note": nil})
}

func TestMCPExpenseWriteBoundaries(t *testing.T) {
	o := newAPIOwner(t)
	api := mcpClient(t, o.web, o.account)
	supplier := apiContact(o, "Atlas")
	_, reader := mcpMember(t, o, models.RoleRead, models.SectionExpenses)
	mcpCall(t, reader, "preview_expense", expenseForm(supplier.ID, nil)).AssertJSONPath("result.structuredContent.total", "1000.00")
	_, other := strangerWithAccount(o.guest.NewBrowser())
	foreign := o.guest.Create(factories.Expense.For(&other))
	mcpWrite(t, api, "update_expense", map[string]any{"expense_id": foreign.ID, "description": "Modified"}).AssertJSONPath("result.isError", true).
		AssertJSONPath("result.content.0.text", "REQUEST_NOT_FOUND. Stop this operation and dependent steps.")
	o.guest.AssertDatabaseHas("expenses", db.Values{"id": foreign.ID, "description": foreign.Description})
	l := line("Stock", "1", "2", "0")
	l["inventory_item_id"] = o.guest.Create(factories.InventoryItem.For(&other)).ID
	mcpCall(t, api, "preview_expense", expenseForm(supplier.ID, map[string]any{"lines": []any{l}})).AssertJSONPath("result.isError", true).
		AssertJSONPath("result.content.0.text", "INVENTORY_ITEM_NOT_FOUND")
}

func TestMCPExpenseWriteCurrency(t *testing.T) {
	for _, tc := range []struct{ country, currency string }{{"DE", "EUR"}, {"US", "USD"}} {
		t.Run(tc.country, func(t *testing.T) {
			o := newAPIOwner(t)
			companyIn(t, o.web, o.account, tc.country)
			api := mcpClient(t, o.web, o.account)
			input := expenseForm(apiContact(o, "Atlas").ID, map[string]any{"currency": tc.currency, "lines": []any{line("Paper", "2", "13.17", "0")}})
			mcpCall(t, api, "preview_expense", input).AssertJSONPath("result.structuredContent.local_currency", tc.currency).AssertJSONPath("result.structuredContent.total_local", "26.34")
			id := mcpResult(mcpConfirmed(t, api, o.web, "create_expense", input).AssertJSONMissingPath("result.isError")).ID
			o.guest.AssertDatabaseHas("expenses", db.Values{"id": id, "currency": tc.currency, "total_local": "26.34"})
		})
	}
}

func TestMCPExpenseWriteForeignPaymentRequiresTheDebitAmount(t *testing.T) {
	o := newAPIOwner(t)
	rest := apiAs(t, o, &o.user)
	api := mcpClient(t, o.web, o.account)
	bank := newBankAccount(o.web, "CZK")
	input := expenseForm(apiContact(o, "Atlas").ID, map[string]any{"currency": "EUR", "exchange_rate": "25", "lines": []any{line("Paper", "1", "10", "0")}})
	mcpCall(t, api, "preview_expense", input).AssertJSONPath("result.structuredContent.total_local", "250.00")
	e := apiRecord(t, rest, o.account, input)
	payment := map[string]any{"expense_id": e.ID, "amount": "10", "bank_account_id": bank.ID, "paid_on": "2026-11-03"}
	mcpConfirmed(t, api, o.web, "record_expense_payment", payment).AssertJSONPath("result.isError", true).
		AssertJSONPath("result.content.0.text", "PAYMENT_ACCOUNT_AMOUNT_REQUIRED. Check account_amount. Use a new request_id for changed input.")
	o.guest.AssertDatabaseCount("expense_payments", 0)
	payment["account_amount"] = "251.50"
	id := mcpResult(mcpConfirmed(t, api, o.web, "record_expense_payment", payment).AssertJSONMissingPath("result.isError")).ID
	o.guest.AssertDatabaseHas("expense_payments", db.Values{"id": id, "amount": "10.00", "account_amount": "251.50", "local_amount": "251.50"})
	o.guest.AssertDatabaseHas("events", db.Values{"expense_id": e.ID, "name": models.EventExpensePaid})
}
