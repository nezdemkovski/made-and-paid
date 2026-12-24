package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"
)

type todoView struct {
	ID            int64         `json:"id"`
	Kind          string        `json:"kind"`
	Category      string        `json:"category"`
	CreatedAs     *string       `json:"created_as"`
	ResolvedAt    *string       `json:"resolved_at"`
	InvoiceNumber *string       `json:"invoice_number"`
	ExpenseNumber *string       `json:"expense_number"`
	Counterparty  *string       `json:"counterparty"`
	DueOn         *string       `json:"due_on"`
	Amount        *string       `json:"amount"`
	Currency      *string       `json:"currency"`
	Movement      *movementView `json:"movement"`
	GeneratorName *string       `json:"expense_generator_name"`
}

func todosPage(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/todos" + query).AssertOK().AssertInertia("Todos/Index")
}

func todosOf(client *laraveltest.Client, query string) []todoView {
	return todosPage(client, query).Prop[[]todoView]("items.data")
}

func resolveTodo(t *testing.T, client *laraveltest.Client, id int64, method, code string) {
	t.Helper()
	submit(t, client.From("/todos"), method, "/todos/"+itoa(id)+"/resolution", nil).AssertRedirect("/todos").AssertFlash("toast.code", code)
}

func TestTheNotificationCentreStartsEmpty(t *testing.T) {
	client, _ := ownerClient(t)

	todosPage(client, "").AssertProp("items.data", []any{}).AssertProp("summary.all", 0).AssertProp("todos", map[string]any{"all": 0}).
		AssertProp("categories", []any{"unpaired_payments", "reminders", "others"})
	client.Get("/dashboard").AssertOK().AssertProp("todos.all", 0)
}

func TestAnExpenseIsRemindedThreeDaysBeforeItIsDueUntilResolved(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	soon := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-07"}))
	record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06", "remind_due_date": false}))
	todosPage(client, "").AssertProp("summary.all", 0)
	client.AssertDatabaseCount("todos", 0)
	client.Command("todos:scan").AssertSuccessful()

	reminders := todosOf(client, "?category=reminders")
	if len(reminders) != 1 || reminders[0].Kind != "expense_due" || *reminders[0].ExpenseNumber != *soon.Number ||
		*reminders[0].DueOn != "2026-12-06" || *reminders[0].Amount != "1000.00" || *reminders[0].Counterparty != supplier.Name {
		t.Fatalf("reminders %+v", reminders)
	}
	client.Get("/dashboard").AssertProp("todos.all", 1)
	todosPage(client, "?category=reminders").AssertProp("summary.reminders", 1)

	resolveTodo(t, client, reminders[0].ID, http.MethodPost, "TODO_RESOLVED")
	client.Command("todos:scan").AssertSuccessful()
	todosPage(client, "?category=reminders").AssertProp("items.data", []any{}).AssertProp("todos.all", 0)
	done := todosOf(client, "?category=reminders&completion=completed")
	if len(done) != 1 || done[0].ResolvedAt == nil {
		t.Fatalf("resolved %+v", done)
	}
	resolveTodo(t, client, done[0].ID, http.MethodDelete, "TODO_REOPENED")
	if got := todosOf(client, "?category=reminders"); len(got) != 1 || got[0].ResolvedAt != nil {
		t.Fatalf("reopened %+v", got)
	}
}

func TestAnExpenseReminderFollowsTheDueDateAndReminderSetting(t *testing.T) {
	for _, change := range []struct {
		name   string
		fields map[string]any
		want   int
	}{
		{"rescheduled", map[string]any{"due_on": "2026-12-07"}, 1},
		{"cleared", map[string]any{"due_on": nil}, 0},
		{"disabled", map[string]any{"due_on": "2026-12-06", "remind_due_date": false}, 0},
	} {
		t.Run(change.name, func(t *testing.T) {
			client, _ := ownerClient(t)
			client.TravelTo(day(t, "2026-12-03"))
			supplier := asseco(t, client)
			original := expenseForm(supplier.ID, map[string]any{"due_on": "2026-12-06"})
			e := record(t, client, original)
			client.Command("todos:scan").AssertSuccessful()
			todosPage(client, "").AssertProp("summary.reminders", 1)

			onExpense(t, client, http.MethodPut, e.ID, "", expenseForm(supplier.ID, change.fields), "EXPENSE_SAVED")
			client.AssertDatabaseMissing("todos", db.Values{"expense_id": e.ID, "resolved_at": nil})
			todosPage(client, "?completion=completed").AssertProp("items.data.0.due_on", "2026-12-06")
			client.Command("todos:scan").AssertSuccessful()
			todosPage(client, "").AssertProp("summary.reminders", 0)
			client.TravelTo(day(t, "2026-12-04"))
			client.Command("todos:scan").AssertSuccessful()
			todosPage(client, "").AssertProp("summary.reminders", change.want)

			onExpense(t, client, http.MethodPut, e.ID, "", original, "EXPENSE_SAVED")
			client.Command("todos:scan").AssertSuccessful()
			todosPage(client, "").AssertProp("summary.reminders", 0)
		})
	}
}

func TestAnOverdueInvoiceIsATodoOnlyOnceTheLastReminderWentUnanswered(t *testing.T) {
	client, _ := ownerClient(t)
	mailtest.New(client)
	client.TravelTo(day(t, "2026-11-02"))
	saveEmailSettings(t, client, map[string]any{"overdue_reminders": "send", "overdue_reminder_days": 3, "repeated_reminders": true})
	buyer := emailedCustomer(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"due": 7, "lines": []any{line("Služba", "1", "1500", "0")}}))

	for _, d := range []string{"2026-11-12", "2026-11-19", "2026-11-26"} {
		remind(t, client, d)
	}
	client.Command("todos:scan").AssertSuccessful()
	todosPage(client, "").AssertProp("summary.all", 0)

	remind(t, client, "2026-12-03")
	reminders := todosOf(client, "?category=reminders")
	if len(reminders) != 1 || reminders[0].Kind != "invoice_overdue" || *reminders[0].InvoiceNumber != *inv.Number || *reminders[0].Amount != "1500.00" {
		t.Fatalf("reminders %+v", reminders)
	}
	contactDetail(client, buyer.ID, "").AssertPropMissing("openTodos")
	if open := asInertia(client).Get("/contacts/" + itoa(buyer.ID)).ReloadOnly("openTodos").Prop[[]todoView]("openTodos"); len(open) != 1 {
		t.Fatalf("the contact's todos %+v", open)
	}

	onInvoice(t, client, http.MethodPost, inv.ID, "/paid", nil)
	client.AssertDatabaseMissing("todos", db.Values{"invoice_id": inv.ID, "resolved_at": nil})
	if done := todosOf(client, "?completion=completed"); len(done) != 1 || done[0].InvoiceNumber == nil {
		t.Fatalf("resolved %+v", done)
	}
}

func TestAPaidProformaNotificationSurvivesManualSettlement(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	p := proforma(t, client, buyer, "none", []any{line("Záloha", "1", "5000", "0")})

	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-12", "amount": "1000"})
	client.AssertDatabaseCount("todos", 0)
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "4000"})
	others := todosOf(client, "?category=others")
	if len(others) != 1 || others[0].Kind != "proforma_paid" || *others[0].InvoiceNumber != *p.Number {
		t.Fatalf("others %+v", others)
	}
	client.Get("/dashboard").AssertProp("todos.all", 1)

	issue(t, client, invoiceForm(buyer.ID, map[string]any{"proforma_id": p.ID, "issued_on": "2024-10-16"}))
	client.Get("/dashboard").AssertProp("todos.all", 1)
	after := todosOf(client, "?category=others")
	if len(after) != 1 || after[0].ID != others[0].ID {
		t.Fatalf("after settlement %+v", after)
	}
}

func TestAProformaPaidTodoGoesWhenThePaymentIsUndone(t *testing.T) {
	client, _ := ownerClient(t)
	p := proforma(t, client, asseco(t, client), "final_invoice", []any{line("Záloha", "1", "5000", "0")})

	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "5000"})
	client.AssertDatabaseHas("todos", db.Values{"invoice_id": p.ID, "kind": "proforma_paid", "resolved_at": nil})
	onInvoice(t, client, http.MethodDelete, p.ID, "/paid", nil)
	client.AssertDatabaseMissing("todos", db.Values{"invoice_id": p.ID, "resolved_at": nil})
	client.Get("/dashboard").AssertProp("todos.all", 0)
	if got := todosOf(client, "?category=others"); len(got) != 0 {
		t.Fatalf("after reversal %+v", got)
	}
}

func TestAProformaThatIssuesItsPaidFinalInvoiceRaisesNoTodo(t *testing.T) {
	client, _ := ownerClient(t)
	p := proforma(t, client, asseco(t, client), "final_invoice_paid", []any{line("Záloha", "1", "5000", "0")})

	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "5000"})
	client.AssertDatabaseCount("todos", 0)
}

func TestExpenseReminderKeepsItsNetAmountThroughPaymentAndReversal(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-11"))
	becomeVatPayer(t, client)
	e := record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"issued_on": "2026-12-10", "due_on": "2026-12-14", "lines": []any{line("Rent", "1", "100", "21")}}))
	client.AssertDatabaseHas("expenses", db.Values{"id": e.ID, "total": "121.00"})
	client.Command("todos:scan").AssertSuccessful()
	reminders := todosOf(client, "?category=reminders")
	if len(reminders) != 1 {
		t.Fatalf("reminders %+v", reminders)
	}
	check := func() {
		t.Helper()
		client.Command("todos:scan").AssertSuccessful()
		client.AssertDatabaseCount("todos", 1)
		todosPage(client, "?category=reminders").AssertProp("summary.reminders", 1).AssertProp("items.data.0.id", reminders[0].ID).AssertProp("items.data.0.amount", "100.00")
	}
	check()
	client.TravelTo(day(t, "2026-12-15"))
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-12-15", "amount": "121", "mark_as_paid": true}, "PAYMENT_RECORDED")
	check()
	onExpense(t, client, http.MethodDelete, e.ID, "/paid", nil, "EXPENSE_UNPAID")
	check()
}

func TestUnpairedPaymentsAreTodosUntilPairedOrDismissed(t *testing.T) {
	client, _ := ownerClient(t)
	account := newBankAccount(client, "CZK")
	onLedger(t, client, http.MethodPatch, account.ID, "", map[string]any{"expense_pairing": true}, "LEDGER_ACCOUNT_SAVED")
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, map[string]any{"lines": []any{line("Nájem", "1", "320", "0")}}))
	imported(t, client, account.ID, "vypis.gpc", gpc(gpcLine{amount: 120, vs: "1", name: "Neznámý dárce"}, gpcLine{amount: -320, vs: "2", name: "Dodavatel Y"}, gpcLine{amount: 0, vs: "3", name: "Zero"}), nil)
	client.AssertDatabaseCount("bank_movements", 2)

	page := todosPage(client, "?category=unpaired_payments").AssertProp("todos.all", 2).AssertProp("summary.unpaired_payments", 2).
		AssertProp("summary.unpaired_incoming", 1).AssertProp("summary.unpaired_outgoing", 1)
	incoming := page.Prop[[]todoView]("items.data")
	if len(incoming) != 1 || incoming[0].Kind != "unpaired_payment" || incoming[0].Movement == nil || incoming[0].Movement.Amount != "120.00" {
		t.Fatalf("incoming %+v", incoming)
	}
	outgoing := todosOf(client, "?category=unpaired_payments&direction=outgoing")
	if len(outgoing) != 1 || outgoing[0].Movement.Amount != "-320.00" {
		t.Fatalf("outgoing %+v", outgoing)
	}

	resolveTodo(t, client, incoming[0].ID, http.MethodPost, "TODO_RESOLVED")
	client.AssertDatabaseHas("bank_movements", db.Values{"id": incoming[0].Movement.ID, "pairing_state": "dismissed"})
	resolveTodo(t, client, incoming[0].ID, http.MethodDelete, "TODO_REOPENED")
	client.AssertDatabaseHas("bank_movements", db.Values{"id": incoming[0].Movement.ID, "pairing_state": "unpaired"})

	path := "/bank/movements/" + itoa(outgoing[0].Movement.ID)
	onMovement(t, client, path, "/pairing", map[string]any{"expense_id": e.ID}, "MOVEMENT_PAIRED")
	onMovement(t, client, "/bank/movements/"+itoa(incoming[0].Movement.ID), "/dismissal", nil, "MOVEMENT_DISMISSED")
	todosPage(client, "?category=unpaired_payments").AssertProp("summary.unpaired_payments", 0).AssertProp("items.data", []any{})
	if done := todosOf(client, "?category=unpaired_payments&completion=completed&direction=outgoing"); len(done) != 1 {
		t.Fatalf("resolved %+v", done)
	}
}

func TestRecurringExpensesAreOtherNotificationsAndAllCanBeResolvedAtOnce(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, nil))
	record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	client.Command("todos:scan").AssertSuccessful()

	others := todosOf(client, "?category=others")
	if len(others) != 1 || others[0].Kind != "recurring_expense" || *others[0].CreatedAs != "draft" || *others[0].GeneratorName != "Pronájem kanceláře" {
		t.Fatalf("others %+v", others)
	}
	client.Get("/dashboard").AssertOK().AssertPropMissing("todoCounts")
	asInertia(client).Get("/dashboard").ReloadOnly("todoCounts").
		AssertProp("todoCounts", map[string]any{"unpaired_payments": 0, "reminders": 1, "others": 1})

	submit(t, client.From("/todos"), http.MethodPost, "/resolved-todos", map[string]any{"category": "others"}).
		AssertRedirect("/todos").AssertFlash("toast.code", "TODOS_RESOLVED").AssertProp("summary.all", 1)
	submit(t, client.From("/todos"), http.MethodPost, "/resolved-todos", nil).AssertRedirect("/todos").AssertProp("summary.all", 0)
}

func TestTheHourlyScanRaisesRemindersForEveryAccount(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	e := record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	other, second := strangerWithAccount(client)
	theirs := record(t, other, expenseForm(asseco(t, other).ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	todosPage(client, "")
	client.AssertDatabaseCount("todos", 0)

	client.Command("todos:scan").AssertSuccessful()
	client.AssertDatabaseHas("todos", db.Values{"expense_id": e.ID, "kind": "expense_due", "resolved_at": nil})
	client.AssertDatabaseHas("todos", db.Values{"account_id": second.ID, "expense_id": theirs.ID, "kind": "expense_due", "resolved_at": nil})
	client.Command("todos:scan").AssertSuccessful()
	client.AssertDatabaseCount("todos", 2)
}

func TestAnotherAccountsNotificationsStayItsOwn(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	client.Command("todos:scan").AssertSuccessful()
	todo := todosOf(client, "")[0]

	other := stranger(client)
	todosPage(other, "").AssertProp("items.data", []any{}).AssertProp("todos.all", 0)
	assertErrorPage(submit(t, other, http.MethodPost, "/todos/"+itoa(todo.ID)+"/resolution", nil), http.StatusNotFound)
	submit(t, other.From("/todos"), http.MethodPost, "/resolved-todos", nil).AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "resolved_at": nil})
	todosPage(client, "").AssertProp("summary.all", 1)

	resolveTodo(t, client, todo.ID, http.MethodPost, "TODO_RESOLVED")
	assertErrorPage(submit(t, other, http.MethodDelete, "/todos/"+itoa(todo.ID)+"/resolution", nil), http.StatusNotFound)
	todosPage(client, "?completion=completed").AssertProp("items.data.0.id", todo.ID).AssertProp("summary.all", 0)
}

func TestExpenseRemindersStartOnlyThreeDaysBeforeTheDueDateAndStayOpenPastIt(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-15"))
	supplier := asseco(t, client)
	for _, due := range []string{"2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17", "2026-12-18", "2026-12-19"} {
		record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-12-01", "due_on": due}))
	}
	for range 2 {
		client.Command("todos:scan").AssertSuccessful()
	}
	client.AssertDatabaseCount("todos", 1)
	todosPage(client, "").AssertProp("items.data.0.due_on", "2026-12-18")
	client.TravelTo(day(t, "2026-12-16"))
	client.Command("todos:scan").AssertSuccessful()
	todosPage(client, "").AssertProp("summary.reminders", 2).AssertProp("items.data.0.due_on", "2026-12-19")
	client.TravelTo(day(t, "2026-12-20"))
	client.Command("todos:scan").AssertSuccessful()
	todosPage(client, "").AssertProp("summary.reminders", 2)
}

func TestLegacyZeroMovementsDoNotInflatePaymentBadges(t *testing.T) {
	client, _ := ownerClient(t)
	bank := newBankAccount(client, "CZK")
	imported(t, client, bank.ID, "old.gpc", gpc(gpcLine{amount: 10, vs: "21", name: "Old"}), nil)
	todosPage(client, "?category=unpaired_payments").AssertProp("todos.all", 1)
	if _, err := db.Exec(client.Context(), "update bank_movements set amount=0 where bank_account_id=?", bank.ID); err != nil {
		t.Fatal(err)
	}
	for _, direction := range []string{"incoming", "outgoing"} {
		todosPage(client, "?category=unpaired_payments&direction="+direction).AssertProp("summary.unpaired_payments", 0).AssertProp("summary.unpaired_incoming", 0).AssertProp("summary.unpaired_outgoing", 0).AssertProp("todos.all", 0).AssertProp("items.data", []any{})
	}
}
