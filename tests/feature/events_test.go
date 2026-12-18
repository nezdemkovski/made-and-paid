package feature_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

type eventView struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	Detail           *string `json:"detail"`
	InvoiceID        *int64  `json:"invoice_id"`
	InvoiceNumber    *string `json:"invoice_number"`
	ExpenseID        *int64  `json:"expense_id"`
	ExpenseNumber    *string `json:"expense_number"`
	EstimateID       *int64  `json:"estimate_id"`
	EstimateNumber   *string `json:"estimate_number"`
	ContactID        *int64  `json:"contact_id"`
	ContactName      *string `json:"contact_name"`
	DocumentTotal    *string `json:"document_total"`
	DocumentCurrency *string `json:"document_currency"`
}

func eventNames(events []eventView) []string {
	out := []string{}
	for _, e := range events {
		out = append(out, e.Name)
	}
	return out
}

func eventsPage(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/events" + query).AssertOK().AssertInertia("Events/Index")
}

func loggedEvents(client *laraveltest.Client, query string) []eventView {
	return eventsPage(client, query).Prop[[]eventView]("events.data")
}

func assertEvents(t *testing.T, got []eventView, want ...string) {
	t.Helper()
	if !slices.Equal(eventNames(got), want) {
		t.Fatalf("events %v, want %v", eventNames(got), want)
	}
}

func TestAnInvoicesTimelineLogsItsChanges(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	hook := subscribeForTest(t, client, models.WebhookEvents)
	draft := issue(t, client, invoiceForm(buyer.ID, map[string]any{"draft": true}))
	invoicePage(client, draft.ID).AssertProp("events", []any{})

	submit(t, client, http.MethodPut, "/invoices/"+itoa(draft.ID), invoiceForm(buyer.ID, map[string]any{"draft": false})).AssertRedirect("/invoices/" + itoa(draft.ID))
	submit(t, client, http.MethodPut, "/invoices/"+itoa(draft.ID), invoiceForm(buyer.ID, map[string]any{"note": "Díky", "due_on": "2026-11-04"})).AssertRedirect("/invoices/" + itoa(draft.ID))
	onInvoice(t, client, http.MethodPost, draft.ID, "/sent", nil)
	onInvoice(t, client, http.MethodPost, draft.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "100"})
	payment := invoicePage(client, draft.ID).Prop[int64]("invoice.payments.0.id")
	onInvoice(t, client, http.MethodDelete, draft.ID, "/payments/"+itoa(payment), nil)
	onInvoice(t, client, http.MethodPost, draft.ID, "/paid", nil)
	onInvoice(t, client, http.MethodDelete, draft.ID, "/paid", nil)
	onInvoice(t, client, http.MethodPost, draft.ID, "/cancellation", nil)
	onInvoice(t, client, http.MethodDelete, draft.ID, "/cancellation", nil)
	onInvoice(t, client, http.MethodPost, draft.ID, "/uncollectible", nil)
	onInvoice(t, client, http.MethodDelete, draft.ID, "/uncollectible", nil)
	onInvoice(t, client, http.MethodPost, draft.ID, "/lock", nil)
	onInvoice(t, client, http.MethodDelete, draft.ID, "/lock", nil)
	submit(t, client, http.MethodDelete, "/invoices/"+itoa(draft.ID), nil).AssertRedirect("/invoices")
	submit(t, client, http.MethodPut, "/trashed-invoices/"+itoa(draft.ID), nil)

	events := invoicePage(client, draft.ID).Prop[[]eventView]("events")
	assertEvents(t, events, "invoice_restored", "invoice_deleted", "invoice_unlocked", "invoice_locked", "invoice_reopened",
		"invoice_uncollectible", "invoice_uncancelled", "invoice_cancelled", "invoice_payment_removed", "invoice_paid",
		"invoice_payment_removed", "invoice_payment_added", "invoice_sent", "invoice_updated", "invoice_created")
	added := events[11]
	if *added.Detail != "100" || *added.InvoiceID != draft.ID || *added.InvoiceNumber != "2026-0001" || *added.ContactID != buyer.ID ||
		*added.ContactName != buyer.Name || *added.DocumentTotal != "308.64" || *added.DocumentCurrency != "CZK" {
		t.Fatalf("payment event %+v", added)
	}
	if *events[9].Detail != "308.64" {
		t.Fatalf("paid event %+v", events[9])
	}
	assertWebhookSequence(t, deliveriesOf(t, client, hook.ID),
		models.WebhookInvoiceCreated, models.WebhookInvoiceUpdated, models.WebhookInvoiceSent,
		models.WebhookInvoicePaymentAdded, models.WebhookInvoicePaymentRemoved, models.WebhookInvoicePaid,
		models.WebhookInvoicePaymentRemoved, models.WebhookInvoiceCancelled, models.WebhookInvoiceCancellationRemoved,
		models.WebhookInvoiceUncollectible, models.WebhookInvoiceUncollectibleRemoved, models.WebhookInvoiceLocked,
		models.WebhookInvoiceUnlocked, models.WebhookInvoiceRemoved, models.WebhookInvoiceRestored)
}

func TestIssuingFromATemplateACorrectionAndAProformaLogTheirOrigin(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	g := saveGenerator(t, client, generatorForm(buyer.ID, map[string]any{"name": "Hosting #m#/#y#"}))
	fromTemplate := issueFromGenerator(t, client, g.ID).Prop[invoiceView]("invoice")
	events := invoicePage(client, fromTemplate.ID).Prop[[]eventView]("events")
	assertEvents(t, events, "invoice_created_from_template")
	if *events[0].Detail != "Hosting 12/2026" {
		t.Fatalf("template detail %q", *events[0].Detail)
	}

	original := issue(t, client, invoiceForm(buyer.ID, nil))
	correction := issue(t, client, invoiceForm(buyer.ID, map[string]any{"document_type": "correction", "corrected_invoice_id": original.ID,
		"note": "Sleva", "lines": []any{line("Sleva", "-1", "10", "21")}}))
	corrected := invoicePage(client, original.ID).Prop[[]eventView]("events")
	assertEvents(t, corrected, "invoice_corrected", "invoice_created")
	if *corrected[0].Detail != *correction.Number {
		t.Fatalf("correction detail %+v", corrected[0])
	}

	proforma := issue(t, client, invoiceForm(buyer.ID, map[string]any{"document_type": "proforma", "proforma_followup": "final_invoice_paid"}))
	onInvoice(t, client, http.MethodPost, proforma.ID, "/paid", nil)
	assertEvents(t, invoicePage(client, proforma.ID).Prop[[]eventView]("events"), "invoice_issued_from_proforma", "invoice_paid", "invoice_created")
}

func TestEstimatesAndExpensesLogTheirChanges(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-10"))
	buyer := asseco(t, client)
	est := offer(t, client, estimateForm(buyer.ID, nil))
	onEstimate(t, client, http.MethodPost, est.ID, "/sent", "ESTIMATE_SENT")
	onEstimate(t, client, http.MethodPost, est.ID, "/order", "ESTIMATE_ORDERED")
	onEstimate(t, client, http.MethodDelete, est.ID, "/order", "ESTIMATE_ORDER_CANCELLED")
	onEstimate(t, client, http.MethodPost, est.ID, "/rejection", "ESTIMATE_REJECTED")
	onEstimate(t, client, http.MethodDelete, est.ID, "/rejection", "ESTIMATE_REJECTION_UNDONE")
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"estimate_id": est.ID}))
	events := estimatePage(client, est.ID).Prop[[]eventView]("events")
	assertEvents(t, events, "estimate_invoiced", "estimate_rejection_cancelled", "estimate_rejected", "estimate_order_cancelled", "estimate_ordered", "estimate_sent")
	if *events[0].EstimateID != est.ID || events[0].EstimateNumber == nil || events[0].DocumentTotal != nil {
		t.Fatalf("estimate event %+v", events[0])
	}

	hook := subscribeForTest(t, client, models.WebhookEvents)
	e := record(t, client, expenseForm(buyer.ID, nil))
	submit(t, client, http.MethodPut, "/expenses/"+itoa(e.ID), expenseForm(buyer.ID, map[string]any{"description": "Nájem"})).AssertRedirect("/expenses/" + itoa(e.ID))
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "400"}, "PAYMENT_RECORDED")
	payment := expensePage(client, e.ID).Prop[int64]("expense.payments.0.id")
	onExpense(t, client, http.MethodDelete, e.ID, "/payments/"+itoa(payment), nil, "PAYMENT_REMOVED")
	onExpense(t, client, http.MethodPost, e.ID, "/paid", nil, "EXPENSE_PAID")
	onExpense(t, client, http.MethodDelete, e.ID, "/paid", nil, "EXPENSE_UNPAID")
	submit(t, client, http.MethodPost, "/expenses/"+itoa(e.ID)+"/lock", nil)
	submit(t, client, http.MethodDelete, "/expenses/"+itoa(e.ID)+"/lock", nil)
	submit(t, client, http.MethodDelete, "/expenses/"+itoa(e.ID), nil).AssertRedirect("/expenses")
	submit(t, client, http.MethodPut, "/trashed-expenses/"+itoa(e.ID), nil)
	draft := record(t, client, expenseForm(buyer.ID, map[string]any{"draft": true}))
	expensePage(client, draft.ID).AssertProp("events", []any{})

	assertEvents(t, expensePage(client, e.ID).Prop[[]eventView]("events"), "expense_restored", "expense_deleted", "expense_unlocked",
		"expense_locked", "expense_unpaid", "expense_paid", "expense_payment_removed", "expense_payment_added", "expense_updated", "expense_created")
	assertWebhookSequence(t, deliveriesOf(t, client, hook.ID),
		models.WebhookExpenseCreated, models.WebhookExpenseUpdated, models.WebhookExpensePaymentAdded,
		models.WebhookExpensePaymentRemoved, models.WebhookExpensePaid, models.WebhookExpensePaymentRemoved,
		models.WebhookExpenseLocked, models.WebhookExpenseUnlocked, models.WebhookExpenseRemoved,
		models.WebhookExpenseRestored)
}

func TestTheEventLogFiltersByCategoryAndPagesFifteenAtATime(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	paid := record(t, client, expenseForm(buyer.ID, map[string]any{"lines": []any{line("Služba", "1", "50", "0")}}))
	onExpense(t, client, http.MethodPost, paid.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "50"}, "PAYMENT_RECORDED")
	doomed := record(t, client, expenseForm(buyer.ID, nil))
	submit(t, client, http.MethodDelete, "/expenses/"+itoa(doomed.ID), nil)

	eventsPage(client, "").AssertProp("categories", []any{"payments", "changes", "deleted"}).AssertProp("events.total", 5)
	payments := loggedEvents(client, "?category=payments")
	assertEvents(t, payments, "expense_paid")
	if *payments[0].ExpenseNumber != *paid.Number || *payments[0].Detail != "50" || *payments[0].DocumentTotal != "50.00" {
		t.Fatalf("payment %+v", payments[0])
	}
	assertEvents(t, loggedEvents(client, "?category=deleted"), "expense_deleted")
	assertEvents(t, loggedEvents(client, "?category=changes"), "expense_created", "expense_created", "contact_created")
	eventsPage(client, "?category=nonsense").AssertProp("filters", map[string]any{}).AssertProp("events.total", 5)

	for i := range 16 {
		addContact(t, client, map[string]any{"name": "Stránkování " + itoa(int64(i))})
	}
	first := eventsPage(client, "").AssertProp("events.per_page", 15).AssertProp("events.last_page", 2)
	if got := first.Prop[[]eventView]("events.data"); len(got) != 15 || *got[0].ContactName != "Stránkování 15" {
		t.Fatalf("first page %+v", got[0])
	}
	if got := loggedEvents(client, "?page=2"); len(got) != 6 {
		t.Fatalf("second page has %d", len(got))
	}
}

func TestAContactsPageAndABankImportLogEvents(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Vývoj", "1", "1210", "0")}}))
	contactDetail(client, buyer.ID, "").AssertPropMissing("events")
	events := asInertia(client).Get("/contacts/" + itoa(buyer.ID)).ReloadOnly("events").Prop[[]eventView]("events")
	assertEvents(t, events, "invoice_created", "contact_created")

	account := newBankAccount(client, "CZK")
	imported(t, client, account.ID, "vypis.gpc", gpc(gpcLine{amount: 1210, vs: *inv.PaymentReference, name: "Klient"}, gpcLine{amount: 5, vs: "1", name: "Někdo"}), nil)
	statement := loggedEvents(client, "?category=payments")
	assertEvents(t, statement, "bank_statement_imported", "invoice_paid")
	var detail map[string]any
	if err := json.Unmarshal([]byte(*statement[0].Detail), &detail); err != nil {
		t.Fatal(err)
	}
	if detail["account"] != "Fio CZK" || detail["imported"] != float64(2) || detail["paired"] != float64(1) || detail["unpaired"] != float64(1) || detail["duplicates"] != float64(0) {
		t.Fatalf("statement detail %v", detail)
	}
}

func TestARecurringExpenseLogsItsCreation(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	g := saveExpenseGenerator(t, client, expenseGeneratorForm(asseco(t, client).ID, map[string]any{"draft": false}))
	created := createdFrom(t, client, g.ID)

	events := expensePage(client, created[0].ID).Prop[[]eventView]("events")
	assertEvents(t, events, "expense_created_recurring", "expense_created")
	if *events[0].Detail != "Pronájem kanceláře" {
		t.Fatalf("detail %+v", events[0])
	}
}

func TestAnotherAccountsEventsStayHidden(t *testing.T) {
	client, _ := ownerClient(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))

	other := stranger(client)
	eventsPage(other, "").AssertProp("events.total", 0)
	assertErrorPage(other.Get("/invoices/"+itoa(inv.ID)), http.StatusNotFound)
	onInvoice(t, client, http.MethodPost, inv.ID, "/lock", nil)
	assertErrorPage(submit(t, other, http.MethodDelete, "/invoices/"+itoa(inv.ID)+"/lock", nil), http.StatusNotFound)
	if invoicePage(client, inv.ID).Prop[*string]("invoice.locked_at") == nil {
		t.Fatal("foreign request unlocked the invoice")
	}
	eventsPage(other, "").AssertProp("events.total", 0)
	assertEvents(t, loggedEvents(client, "?category=changes"), "invoice_locked", "invoice_created", "contact_created")
}

func TestEventAuthorsFollowTheWriterAndTheSource(t *testing.T) {
	s := newInvoicesAPI(t)
	inv := s.create(t, nil)
	writer := s.guest.Create(factories.User, func(u *models.User) { u.Name = "Jana" })
	membership := s.guest.Create(factories.Invitation.For(&s.account).State(factories.Member(writer, models.RoleWrite)))
	editor := s.guest.NewBrowser().ActingAs(&writer)
	path := "/invoices/" + itoa(inv.ID)
	submit(t, editor, http.MethodPut, path, invoiceForm(s.buyer.ID, map[string]any{"note": "Updated"})).AssertRedirect(path)
	onInvoice(t, s.web, http.MethodPost, inv.ID, "/sent", nil)
	invoicePage(s.web, inv.ID).AssertProp("events.0.actor.kind", "member").AssertProp("events.0.actor.name", s.user.Name).
		AssertProp("events.1.actor.name", writer.Name).AssertProp("events.1.actor.membership_id", membership.ID).
		AssertProp("events.2.actor.kind", "api").AssertProp("events.2.actor.name", s.user.Name)
	eventsPage(editor, "").AssertProp("events.data.1.actor.name", writer.Name).AssertPropMissing("events.data.1.actor.email")
}
