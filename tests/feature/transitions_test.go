package feature_test

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

func refusedOnInvoice(t *testing.T, client *laraveltest.Client, method string, id int64, path string, code string) {
	t.Helper()
	assertFlashedError(submit(t, client.From("/invoices/"+itoa(id)), method, "/invoices/"+itoa(id)+path, nil), code)
}

func TestAnInvoiceChangesOnlyAsItsActionsAllow(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	draft := issue(t, client, invoiceForm(buyer.ID, map[string]any{"draft": true}))
	refusedOnInvoice(t, client, http.MethodPost, draft.ID, "/uncollectible", "INVOICE_STATE_UNCHANGED")
	refusedOnInvoice(t, client, http.MethodPost, draft.ID, "/cancellation", "INVOICE_STATE_UNCHANGED")
	refusedOnInvoice(t, client, http.MethodPost, draft.ID, "/lock", "INVOICE_STATE_UNCHANGED")
	client.AssertDatabaseHas("invoices", db.Values{"id": draft.ID, "status": "open", "locked_at": nil})

	paid := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, paid.ID, "/paid", nil)
	refusedOnInvoice(t, client, http.MethodPost, paid.ID, "/paid", "INVOICE_STATE_UNCHANGED")
	refusedOnInvoice(t, client, http.MethodPost, paid.ID, "/uncollectible", "INVOICE_STATE_UNCHANGED")
	assertFlashedError(submit(t, client.From("/invoices/"+itoa(paid.ID)), http.MethodPost, "/invoices/"+itoa(paid.ID)+"/payments",
		map[string]any{"paid_on": "2026-11-05", "amount": "1"}), "INVOICE_STATE_UNCHANGED")
	client.AssertDatabaseCount("invoice_payments", 1)

	onInvoice(t, client, http.MethodPost, paid.ID, "/lock", nil)
	refusedOnInvoice(t, client, http.MethodPost, paid.ID, "/lock", "INVOICE_LOCKED")
}

func TestAVatPayersInvoiceIsCorrectedNotCancelled(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	invoicePage(client, inv.ID).AssertProp("invoice.actions.cancel", false)
	refusedOnInvoice(t, client, http.MethodPost, inv.ID, "/cancellation", "INVOICE_STATE_UNCHANGED")
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "cancelled_at": nil})
}

func TestTheAPIRefusesWhatAnInvoicesActionsDoNotAllow(t *testing.T) {
	s := newInvoicesAPI(t)
	draft := s.create(t, map[string]any{"draft": true})
	assertAPIError(s.api.PostJSON(s.on(draft.ID, "/uncollectible"), nil), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	assertAPIError(s.api.PostJSON(s.on(draft.ID, "/sent"), nil), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	assertAPIError(s.api.PostJSON(s.on(draft.ID, "/paid"), nil), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": draft.ID, "status": "open"})
	s.guest.AssertDatabaseCount("invoice_payments", 0)
}

func TestAPaidExpenseIsNotPaidAgain(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	e := recorded(t, client, expenseForm(supplier.ID, nil)).Prop[struct {
		ID int64 `json:"id"`
	}]("expense")
	onExpense(t, client, http.MethodPost, e.ID, "/paid", nil, "EXPENSE_PAID")
	assertFlashedError(refusedOnExpense(t, client, http.MethodPost, e.ID, "/paid", nil), "EXPENSE_STATE_UNCHANGED")
	assertFlashedError(refusedOnExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1"}), "EXPENSE_STATE_UNCHANGED")
	client.AssertDatabaseCount("expense_payments", 1)

	onExpense(t, client, http.MethodPost, e.ID, "/lock", nil, "EXPENSE_LOCKED")
	assertFlashedError(refusedOnExpense(t, client, http.MethodPost, e.ID, "/lock", nil), "EXPENSE_LOCKED")
}

func TestInvoiceListRowsCarryTheDetailsActions(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	cancelled := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, cancelled.ID, "/cancellation", nil)
	locked := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, locked.ID, "/lock", nil)
	p := proforma(t, client, buyer, "final_invoice_paid", []any{line("Záloha", "1", "5000", "0")})
	onInvoice(t, client, http.MethodPost, p.ID, "/paid", nil)

	type row struct {
		ID      int64          `json:"id"`
		Actions map[string]any `json:"actions"`
	}
	rows := invoiceList(client, "?filter=all&sort=issued_on&order=asc").Prop[[]row]("invoices.data")
	proformas := invoiceList(client, "?filter=proforma").Prop[[]row]("invoices.data")
	for _, r := range append(rows, proformas...) {
		detail := invoicePage(client, r.ID).Prop[map[string]any]("invoice.actions")
		if !reflect.DeepEqual(r.Actions, detail) {
			t.Fatalf("invoice %d: row actions %v, detail %v", r.ID, r.Actions, detail)
		}
	}
	if rows[0].ID != cancelled.ID || rows[0].Actions["record_payment"] != false || rows[0].Actions["email"] != false ||
		rows[1].ID != locked.ID || rows[1].Actions["edit"] != false || rows[1].Actions["unlock"] != true {
		t.Fatalf("rows %+v", rows)
	}
	if len(proformas) != 1 || proformas[0].Actions["unpay"] != false {
		t.Fatalf("proformas %+v", proformas)
	}
}

func TestAPaymentStampsTheDocumentWithTheAppsClock(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC))
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	e := recorded(t, client, expenseForm(buyer.ID, nil)).Prop[struct {
		ID int64 `json:"id"`
	}]("expense")

	paidAt := time.Date(2026, 11, 9, 8, 30, 0, 0, time.UTC)
	client.TravelTo(paidAt)
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-09", "amount": "1"})
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-09", "amount": "1"}, "PAYMENT_RECORDED")
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "updated_at": paidAt})
	client.AssertDatabaseHas("expenses", db.Values{"id": e.ID, "updated_at": paidAt})
}

func TestOnlyOverdueInvoicesCanBeMarkedUncollectible(t *testing.T) {
	s := newInvoicesAPI(t)
	for _, due := range []string{"2026-11-04", "2026-11-05", "2026-11-06"} {
		inv := s.create(t, map[string]any{"due_on": due})
		allowed := due == "2026-11-04"
		invoicePage(s.web, inv.ID).AssertProp("invoice.actions.uncollectible", allowed)
		s.api.PostJSON(s.on(inv.ID, "/sent"), nil).AssertOK().AssertJSONPath("actions.uncollectible", allowed)
		path := s.on(inv.ID, "/uncollectible")
		if allowed {
			s.api.PostJSON(path, nil).AssertOK().AssertJSONPath("status", "uncollectible")
			s.guest.AssertDatabaseHas("events", db.Values{"invoice_id": inv.ID, "name": "invoice_uncollectible"})
			continue
		}
		refusedOnInvoice(t, s.web, http.MethodPost, inv.ID, "/uncollectible", "INVOICE_STATE_UNCHANGED")
		assertAPIError(s.api.PostJSON(path, nil), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
		s.api.Get(s.on(inv.ID, "")).AssertJSONPath("status", "sent")
		s.guest.AssertDatabaseMissing("events", db.Values{"invoice_id": inv.ID, "name": "invoice_uncollectible"})
	}
}
