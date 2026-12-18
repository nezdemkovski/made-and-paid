package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
)

func TestAnInvoiceIsCreatedAndThenTheNextStepOpens(t *testing.T) {
	client, account := ownerClient(t)
	buyer := asseco(t, client)

	next := submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"next_step": "new_invoice"})).
		AssertRedirect("/invoices/create").AssertInertia("Invoices/Create").
		AssertFlash("toast.code", "INVOICE_ISSUED").AssertFlash("toast.params.number", "2026-0001")
	if next.Prop[any]("values") == nil {
		t.Error("the next invoice's form has no starting values")
	}
	client.AssertDatabaseHas("invoices", db.Values{"account_id": account.ID, "number": "2026-0001", "draft": false})

	paid := submit(t, client, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"next_step": "payment"})).
		AssertRedirectContains("?dialog=payment").AssertInertia("Invoices/Show").AssertFlash("toast.code", "INVOICE_CREATED")
	id := paid.Prop[invoiceView]("invoice").ID
	paid.AssertRedirect("/invoices/" + itoa(id) + "?dialog=payment")

	draft := submit(t, client, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"draft": true, "autosave": true})).
		Flash[float64]("draftId")
	submit(t, client, http.MethodPut, "/invoices/"+itoa(int64(draft)), invoiceForm(buyer.ID, map[string]any{"draft": false, "next_step": "email"})).
		AssertRedirect("/invoices/"+itoa(int64(draft))+"?dialog=email").AssertFlash("toast.code", "INVOICE_SAVED")
	client.AssertDatabaseHas("invoices", db.Values{"id": int64(draft), "draft": false, "number": "2026-0003"})

	kept := submit(t, client, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"draft": true, "next_step": "new_invoice"})).
		AssertRedirectContains("/invoices/").AssertInertia("Invoices/Show").AssertFlash("toast.code", "INVOICE_CREATED")
	if kept.Prop[invoiceView]("invoice").Number != nil {
		t.Error("a draft saved with a follow-up step was numbered")
	}

	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"next_step": "archive"})).
		AssertRedirectBackWithErrors("next_step")
	client.AssertDatabaseCount("invoices", 4)
}
