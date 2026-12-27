package feature_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

type expenseView struct {
	ID     int64   `json:"id"`
	Number *string `json:"number"`
	Status string  `json:"status"`
}

func expenseForm(contactID int64, overrides map[string]any) map[string]any {
	form := map[string]any{
		"contact_id": contactID,
		"issued_on":  "2026-11-02",
		"lines":      []any{line("Nájem", "1", "1000", "0")},
	}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func TestStoreExpenseReturnsNoIDWhenItsEventFails(t *testing.T) {
	client, account := ownerClient(t)
	supplier := asseco(t, client)
	data, err := json.Marshal(expenseForm(supplier.ID, nil))
	if err != nil {
		t.Fatal(err)
	}
	var form actions.ExpenseForm
	if err := json.Unmarshal(data, &form); err != nil {
		t.Fatal(err)
	}
	ctx := client.Context()
	if _, err := db.Exec(ctx, "alter table events add constraint reject_expense_event check (expense_id is null)"); err != nil {
		t.Fatal(err)
	}

	id, err := actions.StoreExpense(ctx, account.ID, nil, form)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != "reject_expense_event" {
		t.Fatalf("StoreExpense error = %v, want reject_expense_event", err)
	}
	if id != 0 {
		t.Fatalf("returned rolled-back expense ID %d", id)
	}
	client.AssertDatabaseEmpty("expenses")
	client.AssertDatabaseMissing("events", db.Values{"name": models.EventExpenseCreated})
}

func record(t *testing.T, client *laraveltest.Client, form map[string]any) expenseView {
	t.Helper()
	return recorded(t, client, form).Prop[expenseView]("expense")
}

func recorded(t *testing.T, client *laraveltest.Client, form map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client, http.MethodPost, "/expenses", form).
		AssertRedirectContains("/expenses/").AssertInertia("Expenses/Show").AssertFlash("toast.code", "EXPENSE_CREATED")
}

func expensePage(client *laraveltest.Client, id int64) *webtest.Response {
	return client.Get("/expenses/" + itoa(id)).AssertOK().AssertInertia("Expenses/Show")
}

func expenseList(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/expenses" + query).AssertOK().AssertInertia("Expenses/Index")
}

func onExpense(t *testing.T, client *laraveltest.Client, method string, id int64, path string, body any, code string) *webtest.Response {
	t.Helper()
	return submit(t, client, method, "/expenses/"+itoa(id)+path, body).
		AssertRedirect("/expenses/"+itoa(id)).AssertInertia("Expenses/Show").AssertFlash("toast.code", code)
}

func refusedOnExpense(t *testing.T, client *laraveltest.Client, method string, id int64, path string, body any) *webtest.Response {
	t.Helper()
	return submit(t, client.From("/expenses/"+itoa(id)), method, "/expenses/"+itoa(id)+path, body)
}

func TestAnExpenseIsNumberedSnapshotsItsSupplierAndChargesItsVat(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	supplier := asseco(t, client)
	user := client.Get("/settings/user").AssertOK().Prop[struct {
		Name string `json:"name"`
	}]("user")

	e := recorded(t, client, expenseForm(supplier.ID, map[string]any{"lines": mixedRateLines(), "due_on": "2026-11-16", "original_number": "FV-1001"})).
		AssertProp("expense.number", "N20261101").
		AssertProp("expense.status", "open").AssertProp("expense.display_status", "open").
		AssertProp("expense.supplier.name", "Asseco Central Europe, a.s.").AssertProp("expense.supplier_name", "Asseco Central Europe, a.s.").
		AssertProp("expense.received_on", "2026-11-02").AssertProp("expense.taxable_fulfillment_due", "2026-11-02").
		AssertProp("expense.document_type", "invoice").AssertProp("expense.payment_method", "bank").
		AssertProp("expense.remind_due_date", true).AssertProp("expense.tax_deductible", true).
		AssertProp("expense.vat_rows.0.base", "2900.00").AssertProp("expense.vat_rows.0.vat", "609.00").
		AssertProp("expense.vat_rows.1.vat", "60.13").AssertProp("expense.total", "4170.14").AssertProp("expense.remaining", "4170.14").
		AssertProp("expense.created_by_name", user.Name).
		AssertProp("expense.actions.edit", true).AssertProp("expense.actions.pay", true).AssertProp("expense.actions.unpay", false).
		Prop[expenseView]("expense")

	submit(t, client, http.MethodPut, "/contacts/"+itoa(supplier.ID), map[string]any{"name": "Asseco přejmenovaná", "type": "supplier"}).
		AssertRedirect("/contacts/" + itoa(supplier.ID))
	expensePage(client, e.ID).AssertProp("expense.supplier.name", "Asseco Central Europe, a.s.")
	record(t, client, expenseForm(supplier.ID, nil))
	expenseList(client, "?q=N20261102").AssertProp("expenses.total", 1)
}

func TestAnExpenseReceiptWithOnlyItsTotalAndACustomPaymentMethod(t *testing.T) {
	client, _ := ownerClient(t)

	recorded(t, client, map[string]any{
		"issued_on": "2026-11-03", "received_on": "2026-11-04", "document_type": "bill", "original_number": "UCT-7",
		"payment_method": "custom", "custom_payment_method": "Stravenky", "lines": []any{line("", "1", "1234.50", "0")},
	}).
		AssertProp("expense.document_type", "bill").AssertProp("expense.original_number", "UCT-7").AssertProp("expense.received_on", "2026-11-04").
		AssertProp("expense.custom_payment_method", "Stravenky").AssertProp("expense.total", "1234.50").
		AssertProp("expense.supplier", nil).AssertProp("expense.supplier_name", "")
	recorded(t, client, map[string]any{
		"issued_on": "2026-11-03", "payment_method": "cash", "custom_payment_method": "Stravenky", "lines": []any{line("Oběd", "1", "500", "0")},
	}).AssertProp("expense.custom_payment_method", nil)
}

func TestAVatPayersExpensesSumVatAndSelfAssessReverseCharge(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	supplier := asseco(t, client)
	german := addContact(t, client, map[string]any{"name": "Parita Software GmbH", "country": "DE", "vat_no": "DE123456788", "type": "supplier"})

	recorded(t, client, expenseForm(supplier.ID, map[string]any{"lines": []any{line("Server", "1", "20000", "21"), line("Montáž", "2", "1234.565", "21")}})).
		AssertProp("expense.vat_rows.0.base", "22469.13").AssertProp("expense.vat_rows.0.vat", "4718.52").AssertProp("expense.total", "27187.65")
	recorded(t, client, expenseForm(supplier.ID, map[string]any{
		"transferred_tax_liability": true, "vat_price_mode": "from_total_with_vat", "lines": []any{line("Stavební práce", "1", "1000", "21")},
	})).
		AssertProp("expense.transferred_tax_liability", true).AssertProp("expense.vat_price_mode", "without_vat").
		AssertProp("expense.vat_rows.0.vat", "210.00").AssertProp("expense.total", "1000.00")
	recorded(t, client, expenseForm(german.ID, map[string]any{
		"transferred_tax_liability": true, "currency": "EUR", "exchange_rate": "25.03", "lines": []any{line("Cloud služby", "1", "100", "21")},
	})).
		AssertProp("expense.vat_rows.0.vat", "21.00").AssertProp("expense.vat_rows.0.vat_local", "525.63").AssertProp("expense.total", "100.00").
		AssertProp("expense.total_local", "2503.00")
}

func TestANonPayerCannotSelfAssessAnExpensesVat(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)

	recorded(t, client, expenseForm(supplier.ID, map[string]any{"transferred_tax_liability": true, "lines": []any{line("Stavební práce", "1", "1000", "21")}})).
		AssertProp("expense.transferred_tax_liability", false).AssertProp("expense.total", "1210.00")
}

func TestADraftExpenseIsNumberedWhenFinishedAndAChosenNumberMustBeFree(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)

	draft := recorded(t, client, expenseForm(supplier.ID, map[string]any{"draft": true})).
		AssertProp("expense.number", nil).AssertProp("expense.draft", true).Prop[expenseView]("expense")
	expenseList(client, "").AssertProp("expenses.total", 0)
	path := "/expenses/" + itoa(draft.ID)
	submit(t, client, http.MethodPut, path, expenseForm(supplier.ID, map[string]any{"draft": false})).
		AssertRedirect(path).AssertFlash("toast.code", "EXPENSE_SAVED").
		AssertProp("expense.number", "N20261101").AssertProp("expense.draft", false)

	record(t, client, expenseForm(supplier.ID, map[string]any{"number": "N20261102"}))
	submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", expenseForm(supplier.ID, map[string]any{"number": "N20261102"})).
		AssertRedirectBackWithErrors("number")
	recorded(t, client, expenseForm(supplier.ID, nil)).AssertProp("expense.number", "N20261103")
	submit(t, client.From(path+"/edit"), http.MethodPut, path, expenseForm(supplier.ID, map[string]any{"number": "N20261103"})).
		AssertRedirectBackWithErrors("number")
	submit(t, client, http.MethodPut, path, expenseForm(supplier.ID, map[string]any{"number": "N20261101"})).
		AssertRedirect(path).AssertProp("expense.number", "N20261101")
	issue(t, client, invoiceForm(supplier.ID, map[string]any{"number": "N20261104"}))
	recorded(t, client, expenseForm(supplier.ID, nil)).AssertProp("expense.number", "N20261104")
}

func TestALockedExpenseCannotChangeAndADeletedOneGoesToTheTrash(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, nil))
	path := "/expenses/" + itoa(e.ID)
	trashed := "/trashed-expenses/" + itoa(e.ID)

	onExpense(t, client, http.MethodPost, e.ID, "/lock", nil, "EXPENSE_LOCKED").
		AssertProp("expense.actions.edit", false).AssertProp("expense.actions.unlock", true)
	assertFlashedError(refusedOnExpense(t, client, http.MethodPut, e.ID, "", expenseForm(supplier.ID, nil)), "EXPENSE_LOCKED")
	assertFlashedError(refusedOnExpense(t, client, http.MethodDelete, e.ID, "", nil), "EXPENSE_LOCKED").AssertInertia("Expenses/Show")
	client.Get(path+"/edit").AssertRedirect(path).AssertInertia("Expenses/Show").AssertFlash("error.code", "EXPENSE_LOCKED")
	expenseList(client, "?filter=unlocked").AssertProp("expenses.total", 0)
	onExpense(t, client, http.MethodPost, e.ID, "/paid", nil, "EXPENSE_PAID").AssertProp("expense.status", "paid")
	onExpense(t, client, http.MethodDelete, e.ID, "/lock", nil, "EXPENSE_UNLOCKED").AssertProp("expense.locked_at", nil)

	assertFlashedError(submit(t, client.From("/trashed-expenses"), http.MethodPut, trashed, nil), "EXPENSE_NOT_DELETED")
	submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/expenses").AssertInertia("Expenses/Index").AssertFlash("toast.code", "EXPENSE_TRASHED")
	expenseList(client, "").AssertProp("expenses.total", 0)
	client.Get("/trashed-expenses").AssertOK().AssertInertia("TrashedExpenses/Index").
		AssertProp("expenses.total", 1).AssertProp("expenses.data.0.id", e.ID)
	client.Get(path+"/edit").AssertRedirect(path).AssertInertia("Expenses/Show").AssertFlash("error.code", "EXPENSE_DELETED")
	assertFlashedError(refusedOnExpense(t, client, http.MethodPut, e.ID, "", expenseForm(supplier.ID, nil)), "EXPENSE_DELETED")
	assertFlashedError(refusedOnExpense(t, client, http.MethodPost, e.ID, "/lock", nil), "EXPENSE_DELETED")
	assertFlashedError(refusedOnExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1"}), "EXPENSE_DELETED")
	submit(t, client, http.MethodPut, trashed, nil).AssertRedirect(path).AssertFlash("toast.code", "EXPENSE_RESTORED").AssertProp("expense.deleted_at", nil)

	submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/expenses")
	submit(t, client, http.MethodDelete, trashed, nil).AssertRedirect("/trashed-expenses").AssertFlash("toast.code", "EXPENSE_DELETED")
	client.AssertDatabaseMissing("expenses", db.Values{"id": e.ID})
	client.AssertDatabaseCount("expense_payments", 0)
}

func TestExpensesAreFoundFilteredByMonthSortedAndSummed(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	march := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-03-15", "payment_reference": "123456789"}))
	april := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-04-02", "due_on": "2026-04-16"}))
	november := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-20", "currency": "EUR", "exchange_rate": "25.03", "lines": []any{line("Cloud", "1", "33.33", "0")}}))
	december := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-12-01", "due_on": "2026-12-31"}))
	onExpense(t, client, http.MethodPost, december.ID, "/paid", nil, "EXPENSE_PAID")

	expenseList(client, "?q=123456789").AssertProp("expenses.total", 1).AssertProp("expenses.data.0.id", march.ID)
	expenseList(client, "?q=asseco").AssertProp("expenses.total", 4)
	expenseList(client, "?month=2026-03").AssertProp("expenses.total", 1).AssertProp("expenses.data.0.id", march.ID).
		AssertProp("month.year", 2026).AssertProp("month.no", 3).AssertProp("month.to", "2026-03-31").
		AssertProp("month.previous", "2026-02").AssertProp("month.next", "2026-04")
	expenseList(client, "?month=2026-12").AssertProp("month.next", "2027-01")
	expenseList(client, "?month=2026-04&filter=paid").AssertProp("expenses.total", 1).AssertProp("expenses.data.0.id", april.ID)
	expenseList(client, "?month=2026-13").AssertProp("expenses.total", 4).AssertProp("month", nil)
	expenseList(client, "?month=march").AssertProp("expenses.total", 4).AssertProp("month", nil)
	expenseList(client, "?filter=overdue").AssertProp("expenses.total", 1).AssertProp("expenses.data.0.display_status", "overdue")
	expenseList(client, "?filter=this_month").AssertProp("expenses.total", 1).AssertProp("expenses.data.0.id", december.ID)
	expenseList(client, "?filter=last_month").AssertProp("expenses.data.0.id", november.ID)
	expenseList(client, "?sort=number&order=asc").AssertProp("expenses.data.0.id", march.ID)
	expenseList(client, "?sort=due_on&order=asc").AssertProp("expenses.data.0.id", april.ID).AssertProp("expenses.data.3.due_on", nil)
	expenseList(client, "?sort=due_on").AssertProp("expenses.data.0.id", december.ID).AssertProp("expenses.data.3.due_on", nil).
		AssertProp("summary.all.count", 4).AssertProp("summary.all.amount", "3834.25").
		AssertProp("summary.this_month.count", 1).AssertProp("summary.last_month.amount", "834.25").
		AssertProp("summary.unpaid.count", 3).AssertProp("summary.overdue.count", 1).AssertProp("summary.paid.amount", "1000.00").
		AssertProp("summary.unlocked.count", 4).AssertProp("summary.months.current", "2026-12").AssertProp("summary.months.previous", "2026-11")
}

func TestTheExpenseFormHintsThePreviousNumberAndARepeatedOriginalNumber(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	first := record(t, client, expenseForm(supplier.ID, map[string]any{"original_number": "FA-1"}))
	hints := func(path string, form map[string]any) *webtest.Response {
		return lookUpOnForm(client, path, "hints", form)
	}

	hints("/expenses/create", map[string]any{}).AssertProp("hints.previous_number", "N20261101").AssertProp("hints.same_original_number", nil)
	hints("/expenses/create", map[string]any{"original_number": "FA-1"}).AssertProp("hints.same_original_number", "N20261101")
	hints("/expenses/"+itoa(first.ID)+"/edit", map[string]any{"original_number": "FA-1"}).
		AssertProp("hints.same_original_number", nil).AssertProp("hints.previous_number", nil)
	hints("/expenses/create", map[string]any{"original_number": "FA-2"}).AssertProp("hints.same_original_number", nil)
	submit(t, client, http.MethodDelete, "/expenses/"+itoa(first.ID), nil).AssertRedirect("/expenses")
	hints("/expenses/create", map[string]any{"original_number": "FA-1"}).AssertProp("hints.same_original_number", nil).AssertProp("hints.previous_number", "N20261101")
}

func TestANewExpenseStartsFromTheSettingsOrADuplicate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)

	client.Get("/expenses/create").AssertOK().AssertInertia("Expenses/Create").
		AssertProp("documentDefaults.vat_car_period.from", "2024-01-01").AssertProp("documentDefaults.vat_car_period.to", "2026-12-31").
		AssertProp("values.issued_on", "2026-12-03").AssertProp("values.received_on", "2026-12-03").AssertProp("values.due_on", "2026-12-17").
		AssertProp("values.currency", "CZK").AssertProp("values.document_type", "invoice").AssertProp("values.lines.0.vat_rate", "21").
		AssertProp("values.duplicate_number", nil).AssertProp("documentTypes.1", "bill").AssertPropMissing("preview").AssertPropMissing("hints")
	client.Get("/expenses/create?contact_id="+itoa(supplier.ID)).AssertProp("values.contact_id", supplier.ID)

	src := record(t, client, expenseForm(supplier.ID, map[string]any{"original_number": "FA-9", "private_note": "Jen pro nás", "lines": []any{line("Nájem", "1", "777", "0")}, "tags": []string{"Kancelář"}}))
	client.Get("/expenses/create?duplicate_of="+itoa(src.ID)).AssertProp("values.duplicate_number", "N20261101").AssertProp("values.tags", []string{"Kancelář"}).
		AssertProp("values.contact_id", supplier.ID).AssertProp("values.original_number", "FA-9").AssertProp("values.issued_on", "2026-11-02").
		AssertProp("values.lines.0.unit_price", "777")
}

func TestTheExpensePreviewCalculatesWithoutStoring(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	supplier := asseco(t, client)

	lookUpOnForm(client, "/expenses/create", "preview", expenseForm(supplier.ID, map[string]any{"lines": mixedRateLines(), "vat_price_mode": "from_total_with_vat"})).
		AssertProp("preview.vat_rows.0.base", "2396.69").AssertProp("preview.vat_rows.1.base", "447.42").AssertProp("preview.total", "3501.01").
		AssertProp("preview.line_amounts.2", "99.90").AssertProp("preview.vat_price_mode", "from_total_with_vat").AssertPropMissing("values")
	lookUpOnForm(client, "/expenses/create", "preview", expenseForm(supplier.ID, map[string]any{"transferred_tax_liability": true})).
		AssertProp("preview.transferred_tax_liability", true).AssertProp("preview.vat_price_mode", "without_vat")
	invalid := lookUpOnForm(client, "/expenses/create", "preview", expenseForm(supplier.ID, map[string]any{"issued_on": "2. 11. 2026"})).
		AssertProp("preview.error.code", "DOCUMENT_INVALID")
	if messages := invalid.Prop[[]string]("preview.errors.issued_on"); len(messages) != 1 {
		t.Fatalf("issued_on errors: %v", messages)
	}
	lookUpOnForm(client, "/expenses/create", "nextNumber", map[string]any{"issued_on": "2026-12-03"}).AssertProp("nextNumber.number", "N20261201")
	alienSeries := seriesOf(stranger(client), "expense")[0]
	lookUpOnForm(client, "/expenses/create", "nextNumber", map[string]any{"number_series_id": alienSeries.ID}).
		AssertProp("nextNumber.error.code", "NUMBER_SERIES_NOT_FOUND")
	client.AssertDatabaseCount("expenses", 0)

	e := record(t, client, expenseForm(supplier.ID, nil))
	edit := "/expenses/" + itoa(e.ID) + "/edit"
	client.Get(edit).AssertOK().AssertInertia("Expenses/Edit").AssertProp("expense.number", "N20261101").AssertProp("currencies.0", "CZK")
	lookUpOnForm(client, edit, "preview", expenseForm(supplier.ID, map[string]any{"lines": []any{line("Víc", "2", "100", "0")}})).
		AssertProp("preview.total", "200.00")
	lookUpOnForm(client, edit, "inventorySuggestions", map[string]any{"line_search": "nic"}).AssertProp("inventorySuggestions", []any{})
	assertErrorPage(stranger(client).Get(edit), http.StatusNotFound)
}

func TestAnotherAccountsExpensesAreHidden(t *testing.T) {
	client, account := ownerClient(t)
	supplier := asseco(t, client)
	foreign := stranger(client)
	alienSupplier := addContact(t, foreign, map[string]any{"name": "Cizí dodavatel"})
	mine := client.Create(factories.Expense.For(&account))
	alien := record(t, foreign, expenseForm(alienSupplier.ID, nil))
	onExpense(t, foreign, http.MethodPost, alien.ID, "/paid", nil, "EXPENSE_PAID")
	path := "/expenses/" + itoa(alien.ID)

	expenseList(client, "").AssertProp("expenses.total", 1).AssertProp("expenses.data.0.id", mine.ID).
		AssertProp("summary.all.count", 1).AssertProp("summary.paid.count", 0)
	assertErrorPage(client.Get(path), http.StatusNotFound)
	assertErrorPage(client.Get(path+"/edit"), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPut, path, expenseForm(supplier.ID, nil)), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, path, nil), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, path+"/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1"}), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, path+"/paid", nil), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, path+"/lock", nil), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPut, "/trashed-expenses/"+itoa(alien.ID), nil), http.StatusNotFound)
	assertErrorPage(client.Get("/expenses/create?duplicate_of="+itoa(alien.ID)), http.StatusNotFound)
	lookUpOnForm(client, "/expenses/create", "hints", map[string]any{}).AssertProp("hints.previous_number", mine.Number)
	submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", expenseForm(alienSupplier.ID, nil)).
		AssertRedirectBackWithErrors("contact_id")
	expensePage(foreign, alien.ID).AssertProp("expense.status", "paid").AssertProp("expense.locked_at", nil).
		AssertProp("expense.payments.0.amount", "1000.00").AssertPropCount("expense.payments", 1).AssertProp("expense.deleted_at", nil)
}

func TestExpensesNeedTheExpensesSection(t *testing.T) {
	client, account := ownerClient(t)
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, nil))

	reader := joined(client, account, models.RoleRead)
	expensePage(reader, e.ID)
	assertErrorPage(submit(t, reader, http.MethodPost, "/expenses/"+itoa(e.ID)+"/paid", nil), http.StatusForbidden)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	writer := client.ActingAs(&user)
	assertErrorPage(writer.Get("/expenses"), http.StatusForbidden)
	assertErrorPage(submit(t, writer, http.MethodPost, "/expenses", expenseForm(supplier.ID, nil)), http.StatusForbidden)
	client.AssertDatabaseCount("expenses", 1)
	expensePage(client, e.ID).AssertProp("expense.status", "open")
	invoiceList(writer, "")
}

func TestEditingAnExpenseShowsTheVatStatusItWasRecordedWith(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	before := record(t, client, expenseForm(supplier.ID, nil))
	draft := record(t, client, expenseForm(supplier.ID, map[string]any{"draft": true}))
	becomeVatPayer(t, client)
	after := record(t, client, expenseForm(supplier.ID, nil))

	client.Get("/expenses/"+itoa(before.ID)+"/edit").AssertOK().AssertProp("documentDefaults.vat_payer", false)
	client.Get("/expenses/"+itoa(draft.ID)+"/edit").AssertOK().AssertProp("documentDefaults.vat_payer", true)
	client.Get("/expenses/"+itoa(after.ID)+"/edit").AssertOK().AssertProp("documentDefaults.vat_payer", true)
	client.Get("/expenses/create").AssertOK().AssertProp("documentDefaults.vat_payer", true)

	submit(t, client, http.MethodPut, "/expenses/"+itoa(before.ID), expenseForm(supplier.ID, map[string]any{"description": "Opraveno"})).AssertRedirect("/expenses/" + itoa(before.ID))
	client.Get("/expenses/"+itoa(before.ID)+"/edit").AssertOK().AssertProp("documentDefaults.vat_payer", false)
}

func TestExpenseNumbersMatchTheSeriesOnIssueAndAllowLaterCorrections(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-15"))
	supplier := asseco(t, client)
	form := func(number string) map[string]any {
		return expenseForm(supplier.ID, map[string]any{"issued_on": "2026-12-15", "number": number})
	}
	for _, number := range []string{"D-17", "N2026129", "N202612101", "NAAAA1201"} {
		submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", form(number)).AssertRedirectBackWithErrors("number")
	}
	client.AssertDatabaseCount("expenses", 0)
	record(t, client, form("N20261219"))
	e := record(t, client, form("N20261221"))
	nextNumber(client, "type=expense").AssertProp("nextNumber.number", "N20261222")
	path := "/expenses/" + itoa(e.ID)
	submit(t, client, http.MethodPut, path, form("D-17")).AssertRedirect(path).AssertProp("expense.number", "D-17")
	recorded(t, client, form("")).AssertProp("expense.number", "N20261220")
	submit(t, client, http.MethodPut, path, form("N20261225")).AssertRedirect(path)
	recorded(t, client, form("")).AssertProp("expense.number", "N20261226")
}

func TestExpenseSeriesCanContinueAFullWidthTenDigitNumber(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	submit(t, client, http.MethodPost, "/settings/number-series", map[string]any{"type": "expense", "format": "E#dddddddddd#", "is_default": true}).AssertRedirect("/settings/number-series")
	record(t, client, expenseForm(supplier.ID, map[string]any{"number": "E2147483648"}))
	recorded(t, client, expenseForm(supplier.ID, nil)).AssertProp("expense.number", "E2147483649")
}
