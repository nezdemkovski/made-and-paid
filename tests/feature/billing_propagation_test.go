package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
)

func TestNewBillingDetailsAreWrittenOntoDocumentsIssuedSinceADate(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	old := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-11-30"}))
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01"}))
	pro := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "document_type": "proforma", "proforma_followup": "final_invoice_paid"}))
	locked := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-02"}))
	onInvoice(t, client, http.MethodPost, locked.ID, "/lock", nil)
	est := offer(t, client, estimateForm(buyer.ID, map[string]any{"issued_on": "2026-12-02"}))
	other := stranger(client)
	theirs := issue(t, other, invoiceForm(asseco(t, other).ID, map[string]any{"issued_on": "2026-12-01"}))

	client.PasswordConfirmed()
	submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"name": "Propsaná s.r.o.", "street": "Nová 2", "vat_mode": "non_vat_payer", "vat_no": nil})).
		AssertRedirect("/settings/company")

	client.Get("/settings/company/documents/edit").AssertOK().AssertInertia("BillingPropagation/Edit").
		AssertProp("since", "2026-12-03").AssertProp("counts", nil).
		AssertProp("supplier.name", "Propsaná s.r.o.").AssertProp("supplier.street", "Nová 2")
	client.Get("/settings/company/documents/edit?since=2026-12-01").AssertOK().AssertProp("since", "2026-12-01").
		AssertProp("counts", map[string]any{"invoices": float64(2), "proformas": float64(1), "corrections": float64(0), "estimates": float64(1),
			"total": float64(4), "locked": float64(1), "other_vat": float64(0)})

	submit(t, client, http.MethodPut, "/settings/company/documents", map[string]any{"since": "2026-12-01"}).
		AssertRedirect("/settings/company").AssertFlash("toast.code", "BILLING_PROPAGATED").AssertFlash("toast.params.count", float64(4))

	for _, id := range []int64{inv.ID, pro.ID, locked.ID} {
		invoicePage(client, id).AssertProp("invoice.supplier.name", "Propsaná s.r.o.").AssertProp("invoice.supplier.street", "Nová 2")
	}
	estimatePage(client, est.ID).AssertProp("estimate.supplier.name", "Propsaná s.r.o.")
	invoicePage(client, old.ID).AssertProp("invoice.supplier.name", "Moje firma")
	if invoicePage(client, locked.ID).Prop[string]("invoice.locked_at") == "" {
		t.Fatal("invoice was unlocked")
	}
	invoicePage(other, theirs.ID).AssertProp("invoice.supplier.name", "Cizí firma")
	client.AssertDatabaseHas("events", db.Values{"account_id": account.ID, "name": "billing_details_propagated", "detail": "4"})
	client.Get("/settings/company/documents/edit?since=2026-12-01").AssertProp("counts.total", float64(4))
}

func TestDocumentsOfAnotherVatStatusAreLeftAsTheyAre(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"issued_on": "2026-12-01"}))
	client.PasswordConfirmed()
	becomeVatPayer(t, client)

	client.Get("/settings/company/documents/edit?since=2026-12-01").
		AssertProp("counts.total", float64(0)).AssertProp("counts.other_vat", float64(1))
	submit(t, client, http.MethodPut, "/settings/company/documents", map[string]any{"since": "2026-12-01"}).
		AssertFlash("toast.params.count", float64(0))
	invoicePage(client, inv.ID).AssertProp("invoice.supplier.vat_payer", false)
	client.AssertDatabaseMissing("events", db.Values{"name": "billing_details_propagated"})
}

func TestWritingTheDetailsOntoDocumentsNeedsTheConfirmedPassword(t *testing.T) {
	client, _ := ownerClient(t, fourHourSession)
	client.TravelTo(day(t, "2026-12-03"))
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"issued_on": "2026-12-01"}))
	client.PasswordConfirmed()
	submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"name": "Nová", "vat_mode": "non_vat_payer", "vat_no": nil}))
	client.Travel(3 * time.Hour)

	client.PutJSON("/settings/company/documents", map[string]any{"since": "2026-12-01"}).
		AssertStatus(http.StatusLocked).AssertJSONPath("message", "Password confirmation required.")
	submit(t, client.From("/settings/company/documents/edit?since=2026-12-01"), http.MethodPut, "/settings/company/documents", map[string]any{"since": "2026-12-01"}).
		AssertRedirect("/settings/user/confirm-password")
	invoicePage(client, inv.ID).AssertProp("invoice.supplier.name", "Moje firma")

	client.PasswordConfirmed()
	submit(t, client.From("/settings/company/documents/edit"), http.MethodPut, "/settings/company/documents", map[string]any{}).
		AssertRedirectBackWithErrors("since")
}

func TestBillingConfirmationIncludesLockedInvoicesAndPaymentTaxDocuments(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2024-10-25"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	p := proforma(t, client, buyer, "tax_document", proformaLines)
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "6050"})
	docs := related(t, client, p.ID, "tax_document")
	if len(docs) != 1 {
		t.Fatal(docs)
	}
	original := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2024-10-12"}))
	correction := issue(t, client, invoiceForm(buyer.ID, map[string]any{
		"document_type": "correction", "corrected_invoice_id": original.ID, "issued_on": "2024-10-20",
		"note": "Correction", "lines": []any{line("Discount", "1", "-100", "21")},
	}))
	est := offer(t, client, estimateForm(buyer.ID, map[string]any{"issued_on": "2024-10-23"}))
	draft := issue(t, client, invoiceForm(buyer.ID, map[string]any{"draft": true, "issued_on": "2024-10-13"}))
	trashed := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2024-10-14"}))
	submit(t, client, http.MethodDelete, "/invoices/"+itoa(trashed.ID), nil).AssertRedirect("/invoices")
	saveCompany(t, client, map[string]any{"name": "New supplier", "street": "New street"})
	client.Get("/settings/company/documents/edit?since=2024-10-10").AssertOK().
		AssertProp("counts.total", 5).AssertProp("counts.estimates", 1).AssertProp("counts.invoices", 2).AssertProp("counts.proformas", 1).AssertProp("counts.corrections", 1)
	onInvoice(t, client, http.MethodPost, original.ID, "/lock", nil)
	submit(t, client, http.MethodPut, "/settings/company/documents", map[string]any{"since": "2024-10-10"}).
		AssertFlash("toast.params.count", 5)
	saveCompany(t, client, map[string]any{"street": "Original street"})
	estimatePage(client, est.ID).AssertProp("estimate.supplier.street", "New street")
	publicEstimate(client, est.Token).AssertProp("estimate.supplier.street", "Original street")
	client.Get("/estimates/" + itoa(est.ID) + "/html").AssertOK().AssertSee("Original street")
	client.Get("/public/estimates/" + est.Token + "/html").AssertOK().AssertSee("Original street")
	for _, id := range []int64{p.ID, docs[0], correction.ID, original.ID} {
		invoicePage(client, id).AssertProp("invoice.supplier.name", "New supplier").AssertProp("invoice.supplier.street", "New street")
	}
	for _, id := range []int64{draft.ID, trashed.ID} {
		invoicePage(client, id).AssertProp("invoice.supplier.name", "Nová firma s.r.o.")
	}
	client.AssertDatabaseHas("events", db.Values{"account_id": account.ID, "name": "billing_details_propagated", "detail": "5"})
}
