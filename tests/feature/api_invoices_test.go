package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mails"
	"app/models"
)

type invoicesAPI struct {
	apiOwner
	api   *laraveltest.Client
	buyer models.Contact
}

func newInvoicesAPI(t *testing.T, with ...laraveltest.Option) invoicesAPI {
	t.Helper()
	o := newAPIOwner(t, with...)
	o.guest.TravelTo(time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC))
	buyer := o.guest.Create(factories.Contact.For(&o.account), func(c *models.Contact) {
		c.Name, c.Email = "Odběratel API s.r.o.", new("klient@example.com")
	})
	return invoicesAPI{apiOwner: o, api: o.guest.WithToken(accessToken(t, o.guest, issueCredential(t, o.web, "CLI"))), buyer: buyer}
}

func (s invoicesAPI) path(p string) string {
	return "/api/accounts/" + itoa(s.account.ID) + p
}

func (s invoicesAPI) create(t *testing.T, overrides map[string]any) invoiceView {
	t.Helper()
	return s.api.PostJSON(s.path("/invoices"), invoiceForm(s.buyer.ID, overrides)).AssertCreated().JSON[invoiceView]()
}

func (s invoicesAPI) on(id int64, p string) string {
	return s.path("/invoices/" + itoa(id) + p)
}

func assertAPIError(res *webtest.Response, status int, code string) *webtest.Response {
	return res.AssertStatus(status).AssertJSONPath("error.code", code)
}

func TestTheAPICreatesShowsUpdatesAndTrashesAnInvoice(t *testing.T) {
	s := newInvoicesAPI(t)

	created := s.api.PostJSON(s.path("/invoices"), invoiceForm(s.buyer.ID, map[string]any{"tags": []string{"web"}})).AssertCreated().
		AssertJSONPath("number", "2026-0001").AssertJSONPath("status", "open").AssertJSONPath("total", "308.64").
		AssertJSONPath("client.name", "Odběratel API s.r.o.").AssertJSONPath("tags.0.name", "web").
		AssertJSONPath("actions.lock", true).AssertJSONPath("payments", []any{})
	id := created.JSON[invoiceView]().ID
	s.guest.AssertDatabaseHas("events", db.Values{"account_id": s.account.ID, "invoice_id": id, "name": string(models.EventInvoiceCreated)})

	s.api.Get(s.on(id, "")).AssertOK().AssertJSONPath("id", float64(id)).AssertJSONPath("lines.0.name", "Vývoj")

	s.api.PatchJSON(s.on(id, ""), map[string]any{"note": "Jen poznámka", "due": 30}).AssertOK().
		AssertJSONPath("note", "Jen poznámka").AssertJSONPath("due_on", "2026-12-02").
		AssertJSONPath("lines.0.name", "Vývoj").AssertJSONPath("issued_on", "2026-11-02").AssertJSONPath("total", "308.64").
		AssertJSONPath("tags.0.name", "web")
	s.api.PatchJSON(s.on(id, ""), map[string]any{"lines": []any{line("Konzultace", "1", "1000", "0")}}).AssertOK().
		AssertJSONPath("total", "1000.00").AssertJSONPath("note", "Jen poznámka")

	s.api.Delete(s.on(id, "")).AssertStatus(http.StatusNoContent)
	s.api.Get(s.on(id, "")).AssertOK().AssertJSONPathWhere[string]("deleted_at", func(v string) bool { return v != "" })
	s.api.Get(s.path("/invoices")).AssertOK().AssertJSONPath("total", float64(0))
}

func TestTheAPIListsInvoicesWithThePagesAndChangeWindowFilters(t *testing.T) {
	s := newInvoicesAPI(t)
	other := s.guest.Create(factories.Contact.For(&s.account), func(c *models.Contact) { c.Name = "Druhý klient" })
	first := s.create(t, map[string]any{"lines": []any{line("Hosting", "1", "100", "0")}})
	proforma := s.create(t, map[string]any{"document_type": "proforma", "contact_id": other.ID})
	s.guest.TravelTo(time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC))
	s.api = s.guest.WithToken(accessToken(t, s.guest, issueCredential(t, s.web, "CLI 2")))
	late := s.create(t, map[string]any{"issued_on": "2026-11-20"})
	s.api.PostJSON(s.on(first.ID, "/paid"), nil).AssertOK()
	s.api.PostJSON(s.path("/invoices"), invoiceForm(s.buyer.ID, map[string]any{"draft": true})).AssertCreated()

	s.api.Get(s.path("/invoices")).AssertOK().
		AssertJSONPath("total", float64(3)).AssertJSONPath("per_page", float64(40)).
		AssertJSONPath("data.0.id", float64(late.ID)).AssertJSONPath("data.0.total", "308.64")
	s.api.Get(s.path("/invoices?status=paid")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(first.ID))
	s.api.Get(s.path("/invoices?filter=unpaid")).AssertOK().AssertJSONPath("total", float64(2))
	s.api.Get(s.path("/invoices?filter=drafts")).AssertOK().AssertJSONPath("total", float64(1))
	s.api.Get(s.path("/invoices?document_type=proforma")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(proforma.ID))
	s.api.Get(s.path("/invoices?number="+*late.Number)).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(late.ID))
	s.api.Get(s.path("/invoices?contact_id="+itoa(other.ID))).AssertOK().AssertJSONPath("total", float64(1)).
		AssertJSONPathWhere[string]("first_page_url", func(u string) bool { return strings.Contains(u, "contact_id="+itoa(other.ID)) })
	s.api.Get(s.path("/invoices?q=Hosting")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(first.ID))
	s.api.Get(s.path("/invoices?since=2026-11-10T00:00:00Z")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(late.ID))
	s.api.Get(s.path("/invoices?until=2026-11-10T00:00:00Z")).AssertOK().AssertJSONPath("total", float64(2))
	s.api.Get(s.path("/invoices?updated_since=2026-11-10T00:00:00Z")).AssertOK().AssertJSONPath("total", float64(2)).
		AssertJSONPathWhere[string]("first_page_url", func(u string) bool { return strings.Contains(u, "updated_since=") })

	s.create(t, map[string]any{"proforma_id": proforma.ID, "contact_id": other.ID})
	s.api.Get(s.path("/invoices")).AssertOK().AssertJSONPath("total", float64(4))
	s.api.Get(s.path("/invoices?filter=all")).AssertOK().AssertJSONPath("total", float64(3))
	invoiceList(s.web, "").AssertProp("invoices.total", 3)
}

func TestTheAPIValidatesInvoicesWithThePagesRules(t *testing.T) {
	s := newInvoicesAPI(t)
	invalid := assertAPIError(s.api.PostJSON(s.path("/invoices"), map[string]any{"lines": []any{}, "currency": "XXX"}),
		http.StatusUnprocessableEntity, "VALIDATION_FAILED")
	invalid.AssertJSONPathWhere[[]any]("errors.issued_on", func(m []any) bool { return len(m) == 1 }).
		AssertJSONPathWhere[[]any]("errors.currency", func(m []any) bool { return len(m) == 1 })
	assertAPIError(s.api.PostJSON(s.path("/invoices"), invoiceForm(0, map[string]any{"contact_id": nil})), http.StatusBadRequest, "CLIENT_REQUIRED").
		AssertJSONPathWhere[[]any]("errors.contact_id", func(m []any) bool { return len(m) == 1 })
	s.guest.AssertDatabaseCount("invoices", 0)
}

func TestTheAPIRunsTheInvoicesActions(t *testing.T) {
	s := newInvoicesAPI(t)
	inv := s.create(t, map[string]any{"due_on": "2026-11-04"})

	s.api.PostJSON(s.on(inv.ID, "/lock"), nil).AssertOK().
		AssertJSONPathWhere[string]("locked_at", func(v string) bool { return v != "" }).AssertJSONPath("actions.edit", false)
	assertAPIError(s.api.PatchJSON(s.on(inv.ID, ""), map[string]any{"note": "x"}), http.StatusBadRequest, "INVOICE_LOCKED")
	assertAPIError(s.api.Delete(s.on(inv.ID, "")), http.StatusBadRequest, "INVOICE_LOCKED")
	s.api.Delete(s.on(inv.ID, "/lock")).AssertOK().AssertJSONPath("locked_at", nil)

	s.api.PostJSON(s.on(inv.ID, "/sent"), nil).AssertOK().AssertJSONPath("status", "sent")
	s.api.PostJSON(s.on(inv.ID, "/cancellation"), nil).AssertOK().AssertJSONPath("status", "cancelled")
	s.api.Delete(s.on(inv.ID, "/cancellation")).AssertOK().AssertJSONPath("status", "sent")
	s.api.PostJSON(s.on(inv.ID, "/uncollectible"), nil).AssertOK().AssertJSONPath("status", "uncollectible")
	s.api.Delete(s.on(inv.ID, "/uncollectible")).AssertOK().AssertJSONPath("status", "sent")
	s.api.PostJSON(s.on(inv.ID, "/paid"), nil).AssertOK().AssertJSONPath("status", "paid").AssertJSONPath("payments.0.amount", "308.64")
	s.api.Delete(s.on(inv.ID, "/paid")).AssertOK().AssertJSONPath("status", "sent").AssertJSONPath("payments", []any{})

	copied := s.api.PostJSON(s.on(inv.ID, "/duplicates"), nil).AssertCreated().
		AssertJSONPath("number", "2026-0002").AssertJSONPath("issued_on", "2026-11-05").JSON[invoiceView]()
	if copied.ID == inv.ID {
		t.Fatal("the duplicate is the same invoice")
	}
	s.guest.AssertDatabaseHas("events", db.Values{"invoice_id": inv.ID, "name": string(models.EventInvoiceLocked)})
}

func TestAnExistingProformaPaymentCanBeTaxedOnlyOnce(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	withBankAccount(s.web)
	lines := []any{line("Service", "1", "5000", "21")}
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "none", "lines": lines})
	path := s.on(p.ID, "/payments")
	s.api.PostJSON(path, map[string]any{"paid_on": "2026-11-03", "amount": "1210", "payment_reference": "999"}).AssertCreated()
	paid := s.api.PostJSON(path, map[string]any{"paid_on": "2026-11-04", "amount": "605"}).AssertCreated().
		AssertJSONPath("remaining", "4235.00").JSON[paymentsView]()
	if len(paid.Payments) != 2 {
		t.Fatal("expected two payments")
	}
	first := path + "/" + itoa(paid.Payments[0].ID)
	second := path + "/" + itoa(paid.Payments[1].ID)
	issue := first + "/tax-document"
	_, reader := activityMember(t, s.apiOwner, models.RoleRead, models.SectionInvoices)
	reader.Get(s.on(p.ID, "")).AssertOK().AssertJSONPath("payments.0.can_issue_tax_document", false).AssertJSONPath("payments.0.can_remove", false)
	reader.PostJSON(issue, nil).AssertForbidden()
	_, restricted := activityMember(t, s.apiOwner, models.RoleWrite, models.SectionExpenses)
	restricted.PostJSON(issue, nil).AssertForbidden()
	other := s.create(t, map[string]any{"document_type": "proforma"})
	assertAPIError(s.api.PostJSON(s.on(other.ID, "/payments/"+itoa(paid.Payments[0].ID)+"/tax-document"), nil), http.StatusNotFound, "PAYMENT_NOT_FOUND")
	doc := s.api.PostJSON(issue, nil).AssertCreated().
		AssertJSONPath("document_type", "tax_document").AssertJSONPath("proforma_id", float64(p.ID)).
		AssertJSONPath("total", "1210.00").AssertJSONPath("paid_on", "2026-11-03").AssertJSONPath("taxable_fulfillment_due", "2026-11-03").
		AssertJSONPath("vat_rows.0.base", "1000.00").AssertJSONPath("vat_rows.0.vat", "210.00").JSON[invoiceView]()
	assertAPIError(s.api.PostJSON(issue, nil), http.StatusBadRequest, "TAX_DOCUMENT_ALREADY_EXISTS")
	assertAPIError(s.api.Delete(first), http.StatusBadRequest, "PROFORMA_HAS_DOCUMENTS")
	s.api.Get(s.on(p.ID, "")).AssertOK().AssertJSONCount("related", 1).AssertJSONCount("payments", 2).
		AssertJSONPath("paid_amount", "1815.00").AssertJSONPath("payments.0.tax_document_id", float64(doc.ID)).
		AssertJSONPath("payments.0.can_issue_tax_document", false).AssertJSONPath("payments.0.can_remove", false).
		AssertJSONPath("payments.1.tax_document_id", nil).AssertJSONPath("payments.1.can_issue_tax_document", true).
		AssertJSONPath("payments.1.can_remove", true)
	s.guest.AssertDatabaseHas("events", db.Values{"invoice_id": doc.ID, "name": models.EventInvoiceCreated})
	s.guest.AssertDatabaseHas("events", db.Values{"invoice_id": p.ID, "name": models.EventInvoiceIssuedFromProforma, "detail": doc.Number})
	s.guest.AssertDatabaseCount("invoice_payments", 2)
	s.guest.AssertDatabaseCount("bank_movements", 2)
	lookUpOnForm(s.web, "/invoices/create", "preview", invoiceForm(s.buyer.ID, map[string]any{
		"issued_on": "2026-11-05", "tax_document_ids": []int64{doc.ID}, "lines": lines,
	})).AssertProp("preview.advances_total", "1210.00").AssertProp("preview.payable", "4840.00")
	final := s.create(t, map[string]any{"proforma_id": p.ID, "issued_on": "2026-11-05", "lines": lines})
	s.api.Get(s.on(final.ID, "")).AssertOK().AssertJSONCount("advances", 2).
		AssertJSONPath("advances_total", "1815.00").AssertJSONPath("payable", "4235.00")
	s.api.Get(s.on(doc.ID, "")).AssertOK().AssertJSONPath("settled_by_id", float64(final.ID))
	assertAPIError(s.api.PostJSON(second+"/tax-document", nil), http.StatusBadRequest, "PROFORMA_HAS_DOCUMENTS")
	assertAPIError(s.api.Delete(second), http.StatusBadRequest, "PROFORMA_HAS_DOCUMENTS")
}

func TestADeferredTaxDocumentUsesTheFixingOfThePaymentDay(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	p := s.create(t, map[string]any{
		"document_type": "proforma", "proforma_followup": "none", "currency": "EUR", "exchange_rate": "24",
		"lines": []any{line("Service", "1", "400", "21")},
	})
	path := s.on(p.ID, "/payments")
	paid := s.api.PostJSON(path, map[string]any{"paid_on": "2026-11-03", "amount": "484", "account_amount": "11616"}).AssertCreated().JSON[paymentsView]()
	const fixing = "https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/daily.txt?date=03.11.2026"
	fx := httpclienttest.New(s.guest).Respond(fixing, httpclienttest.Text("03 Nov 2026 #210\nCountry|Currency|Amount|Code|Rate\nEMU|euro|1|EUR|24.495\n")).PreventStrayRequests()
	s.api.PostJSON(path+"/"+itoa(paid.Payments[0].ID)+"/tax-document", nil).AssertCreated().
		AssertJSONPath("issued_on", "2026-11-05").AssertJSONPath("taxable_fulfillment_due", "2026-11-03").
		AssertJSONPath("exchange_rate", "24.495000").AssertJSONPath("vat_rows.0.vat_local", "2057.58").AssertJSONPath("total_local", "11855.58")
	fx.AssertSentCount(1)
	s.api.Get(s.on(p.ID, "")).AssertOK().AssertJSONPath("exchange_rate", "24.000000")
}

func TestAMissingFixingDoesNotIssueATaxDocumentAtTheProformaRate(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	withBankAccount(s.web)
	p := s.create(t, map[string]any{
		"document_type": "proforma", "proforma_followup": "tax_document", "currency": "EUR", "exchange_rate": "24",
		"lines": []any{line("Service", "1", "400", "21")},
	})
	httpclienttest.New(s.guest).Respond("https://www.cnb.cz/*", httpclienttest.Text("")).PreventStrayRequests()
	res := s.api.PostJSON(s.on(p.ID, "/payments"), map[string]any{"paid_on": "2026-11-03", "amount": "484", "account_amount": "11616"})
	assertAPIError(res, http.StatusBadRequest, "TAX_DOCUMENT_EXCHANGE_RATE_REQUIRED")
	s.api.Get(s.on(p.ID, "")).AssertOK().AssertJSONCount("related", 0).AssertJSONCount("payments", 0).AssertJSONPath("paid_amount", "0.00")
	s.guest.AssertDatabaseCount("bank_movements", 0)
}

func TestAPaymentCannotBeTaxedFromAnotherAccount(t *testing.T) {
	s := newInvoicesAPI(t)
	foreign, _ := strangerWithAccount(s.guest.NewBrowser())
	becomeVatPayer(t, foreign)
	p := proforma(t, foreign, asseco(t, foreign), "none", proformaLines)
	paid := onInvoice(t, foreign, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-12", "amount": "100"}).Prop[paymentsView]("invoice")
	id := paid.Payments[0].ID
	assertAPIError(s.api.PostJSON(s.on(p.ID, "/payments/"+itoa(id)+"/tax-document"), nil), http.StatusNotFound, "INVOICE_NOT_FOUND")
	s.guest.AssertDatabaseHas("invoice_payments", db.Values{"id": id, "invoice_id": p.ID, "tax_document_id": nil})
	s.guest.AssertDatabaseCount("invoices", 1)
}

func TestDeletingAPaymentTaxDocumentReleasesOnlyItsPaymentAndPreventsRestoringTheOldDocument(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	withBankAccount(s.web)
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "none"})
	path := s.on(p.ID, "/payments")
	paid := s.api.PostJSON(path, map[string]any{"paid_on": "2026-11-03", "amount": "121"}).AssertCreated().JSON[paymentsView]()
	payment := path + "/" + itoa(paid.Payments[0].ID)
	issue := payment + "/tax-document"
	old := s.api.PostJSON(issue, nil).AssertCreated().JSON[invoiceView]()
	s.api.Delete(s.on(old.ID, "")).AssertNoContent()
	s.api.Get(s.on(p.ID, "")).AssertOK().AssertJSONPath("payments.0.tax_document_id", nil).
		AssertJSONPath("payments.0.can_issue_tax_document", true).AssertJSONPath("payments.0.can_remove", true)
	s.web.Get("/trashed-invoices").AssertProp("invoices.data.0.actions.restore", false)
	s.web.Get("/invoices/"+itoa(old.ID)).AssertProp("invoice.actions.restore", false)
	replacement := s.api.PostJSON(issue, nil).AssertCreated().AssertJSONPath("total", "121.00").JSON[invoiceView]()
	assertFlashedError(submit(t, s.web.From("/trashed-invoices"), http.MethodPut, "/trashed-invoices/"+itoa(old.ID), nil), "INVOICE_STATE_UNCHANGED")
	s.api.Get(s.on(p.ID, "")).AssertJSONCount("related", 1).AssertJSONPath("payments.0.tax_document_id", float64(replacement.ID))
	s.guest.AssertDatabaseCount("bank_movements", 1)
	s.api.Delete(s.on(replacement.ID, "")).AssertNoContent()
	s.api.Delete(payment).AssertNoContent()
	s.guest.AssertDatabaseCount("bank_movements", 0)
}

func TestIssuingASettlementDraftClaimsAllOfItsAdvancesOrNone(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "none"})
	path := s.on(p.ID, "/payments")
	s.api.PostJSON(path, map[string]any{"paid_on": "2026-11-03", "amount": "121"}).AssertCreated()
	paid := s.api.PostJSON(path, map[string]any{"paid_on": "2026-11-04", "amount": "60"}).AssertCreated().JSON[paymentsView]()
	var ids []int64
	for _, payment := range paid.Payments {
		doc := s.api.PostJSON(path+"/"+itoa(payment.ID)+"/tax-document", nil).AssertCreated().JSON[invoiceView]()
		ids = append(ids, doc.ID)
	}
	draft := s.create(t, map[string]any{"draft": true, "tax_document_ids": ids})
	other := s.create(t, map[string]any{"tax_document_ids": ids[1:]})
	publish := func() *webtest.Response {
		return s.api.PatchJSON(s.on(draft.ID, ""), map[string]any{"draft": false})
	}
	assertAPIError(publish(), http.StatusBadRequest, "TAX_DOCUMENT_SETTLED")
	s.api.Get(s.on(draft.ID, "")).AssertOK().AssertJSONPath("draft", true)
	s.api.Get(s.on(ids[0], "")).AssertOK().AssertJSONPath("settled_by_id", nil)
	s.api.Get(s.on(ids[1], "")).AssertOK().AssertJSONPath("settled_by_id", float64(other.ID))
	s.api.Delete(s.on(other.ID, "")).AssertNoContent()
	if _, err := db.Table("invoices").WhereEq("id", ids[1]).Update(s.web.Context(), db.Values{"status": "cancelled"}); err != nil {
		t.Fatal(err)
	}
	assertAPIError(publish(), http.StatusBadRequest, "TAX_DOCUMENT_NOT_FOUND")
	s.api.Get(s.on(draft.ID, "")).AssertOK().AssertJSONPath("draft", true)
	for _, id := range ids {
		s.api.Get(s.on(id, "")).AssertOK().AssertJSONPath("settled_by_id", nil)
	}
	s.api.Delete(s.on(ids[1], "/cancellation")).AssertOK()
	publish().AssertOK().AssertJSONPath("draft", false).AssertJSONPath("advances_total", "181.00")
	for _, id := range ids {
		s.api.Get(s.on(id, "")).AssertOK().AssertJSONPath("settled_by_id", float64(draft.ID))
	}
}

func TestOnlyThePaymentWithATaxDocumentIsProtectedFromRemoval(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "none"})
	path := s.on(p.ID, "/payments")
	s.api.PostJSON(path, map[string]any{"paid_on": "2026-11-03", "amount": "100"}).AssertCreated()
	paid := s.api.PostJSON(path, map[string]any{"paid_on": "2026-11-04", "amount": "80"}).AssertCreated().JSON[paymentsView]()
	s.api.PostJSON(path+"/"+itoa(paid.Payments[0].ID)+"/tax-document", nil).AssertCreated()
	s.api.Delete(path + "/" + itoa(paid.Payments[1].ID)).AssertNoContent()
	s.api.Get(s.on(p.ID, "")).AssertJSONCount("payments", 1).AssertJSONPath("paid_amount", "100.00").AssertJSONCount("related", 1)
}

func TestOnlyVatPayersCanIssueTaxDocumentsForProformaPayments(t *testing.T) {
	s := newInvoicesAPI(t)
	for _, kind := range []string{"invoice", "proforma"} {
		p := s.create(t, map[string]any{"document_type": kind, "proforma_followup": "none"})
		path := s.on(p.ID, "/payments")
		paid := s.api.PostJSON(path, map[string]any{"paid_on": "2026-11-03", "amount": "100"}).AssertCreated().JSON[paymentsView]()
		assertAPIError(s.api.PostJSON(path+"/"+itoa(paid.Payments[0].ID)+"/tax-document", nil), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	}
	s.guest.AssertDatabaseCount("invoices", 2)
}

func TestTheAPIRecordsAndRemovesInvoicePayments(t *testing.T) {
	s := newInvoicesAPI(t)
	inv := s.create(t, nil)

	assertAPIError(s.api.PostJSON(s.on(inv.ID, "/payments"), map[string]any{"paid_on": "2026-11-06", "amount": ""}), http.StatusUnprocessableEntity, "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.amount", func(m []any) bool { return len(m) == 1 })
	assertAPIError(s.api.PostJSON(s.on(inv.ID, "/payments"), map[string]any{"paid_on": "2026-11-06", "amount": "-5"}), http.StatusBadRequest, "PAYMENT_AMOUNT_INVALID")
	s.api.PostJSON(s.on(inv.ID, "/payments"), map[string]any{"paid_on": "2026-11-05", "amount": "100"}).AssertCreated().
		AssertJSONPath("status", "open").AssertJSONPath("payments.0.amount", "100.00").AssertJSONPath("remaining", "208.64")
	paid := s.api.PostJSON(s.on(inv.ID, "/payments"), map[string]any{"paid_on": "2026-11-06"}).AssertCreated().
		AssertJSONCount("payments", 2).AssertJSONPath("payments.1.amount", "208.64").AssertJSONPath("remaining", "0.00").
		AssertJSONPath("status", "paid").AssertJSONPath("paid_on", "2026-11-06")
	payment := paid.JSON[struct {
		Payments []struct {
			ID int64 `json:"id"`
		} `json:"payments"`
	}]().Payments[1].ID
	assertAPIError(s.api.PostJSON(s.on(inv.ID, "/payments"), map[string]any{"paid_on": "2026-11-06", "amount": "1"}), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")

	s.api.Delete(s.on(inv.ID, "/payments/"+itoa(payment))).AssertStatus(http.StatusNoContent)
	s.api.Get(s.on(inv.ID, "")).AssertOK().AssertJSONPath("status", "open").AssertJSONPath("remaining", "208.64")
	assertAPIError(s.api.Delete(s.on(inv.ID, "/payments/"+itoa(payment))), http.StatusNotFound, "PAYMENT_NOT_FOUND")
}

func TestTheAPIIssuesProformasAndCorrections(t *testing.T) {
	s := newInvoicesAPI(t)
	proforma := s.create(t, map[string]any{"document_type": "proforma"})
	s.api.PostJSON(s.on(proforma.ID, "/payments"), map[string]any{"paid_on": "2026-11-05", "amount": proforma.Total}).AssertCreated().
		AssertJSONPath("status", "paid").AssertJSONPath("related.0.document_type", "invoice")

	becomeVatPayer(t, s.web)
	inv := s.create(t, nil)
	prefill := s.api.Get(s.path("/invoices/create?correction_of="+itoa(inv.ID))).AssertOK().
		AssertJSONPath("document_type", "correction").AssertJSONPath("corrected_invoice_id", float64(inv.ID)).
		AssertJSONPath("lines.0.quantity", "-2.5")
	values := prefill.JSON[map[string]any]()
	values["issued_on"], values["note"] = "2026-11-05", "Vrácení služby"
	s.api.PostJSON(s.path("/invoices"), values).AssertCreated().
		AssertJSONPath("document_type", "correction").AssertJSONPath("corrected_invoice_id", float64(inv.ID)).
		AssertJSONPathWhere[string]("total", func(v string) bool { return strings.HasPrefix(v, "-") })
}

func TestTheAPIEmailsAnInvoiceWithTheAccountsTemplate(t *testing.T) {
	s := newInvoicesAPI(t)
	emails := mailtest.New(s.guest)
	inv := s.create(t, nil)

	s.api.PostJSON(s.on(inv.ID, "/emails"), map[string]any{}).AssertCreated().
		AssertJSONPath("status", "sent").AssertJSONPath("to", "klient@example.com").AssertJSONPath("subject", "Faktura č. 2026-0001")
	emails.AssertSent(func(_ mails.Document, email *mail.Email) bool {
		return email.HasTo("klient@example.com") && strings.Contains(email.Text, "/public/invoices/"+inv.Token)
	})
	s.api.Get(s.on(inv.ID, "")).AssertOK().AssertJSONPath("status", "sent")

	s.api.PostJSON(s.on(inv.ID, "/emails"), map[string]any{"to": "jiny@example.com", "subject": "Vlastní #no#", "body": "Text"}).AssertCreated().
		AssertJSONPath("to", "jiny@example.com").AssertJSONPath("subject", "Vlastní 2026-0001")
	emails.AssertSentTimes[mails.Document](2)

	assertAPIError(s.api.PostJSON(s.on(inv.ID, "/emails"), map[string]any{"subject": ""}), http.StatusUnprocessableEntity, "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.subject", func(m []any) bool { return len(m) == 1 })
	assertAPIError(s.api.PostJSON(s.on(inv.ID, "/emails"), map[string]any{"to": "neplatny"}), http.StatusBadRequest, "EMAIL_INVALID")
	emails.AssertSentTimes[mails.Document](2)
}

func TestTheAPIDownloadsTheInvoicePdf(t *testing.T) {
	s := newInvoicesAPI(t)
	httpclienttest.New(s.guest).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake"))
	inv := s.create(t, nil)

	res := s.api.Get(s.on(inv.ID, "/pdf")).AssertOK().AssertHeader("Content-Type", "application/pdf").
		AssertHeaderContains("Content-Disposition", "attachment")
	if string(res.Body) != "%PDF-1.7 fake" {
		t.Fatalf("body %q", res.Body)
	}
}

func TestTheAPIKeepsInvoicesWithinTheirAccount(t *testing.T) {
	s := newInvoicesAPI(t)
	foreignWeb, _ := strangerWithAccount(s.guest)
	foreign := issue(t, foreignWeb, invoiceForm(asseco(t, foreignWeb).ID, nil))
	mine := s.create(t, nil)

	s.api.Get(s.path("/invoices")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(mine.ID))
	for _, res := range []*webtest.Response{
		s.api.Get(s.on(foreign.ID, "")),
		s.api.PatchJSON(s.on(foreign.ID, ""), map[string]any{"note": "cizí"}),
		s.api.Delete(s.on(foreign.ID, "")),
		s.api.PostJSON(s.on(foreign.ID, "/lock"), nil),
		s.api.PostJSON(s.on(foreign.ID, "/paid"), nil),
		s.api.PostJSON(s.on(foreign.ID, "/cancellation"), nil),
		s.api.PostJSON(s.on(foreign.ID, "/payments"), map[string]any{"paid_on": "2026-11-05", "amount": "1"}),
		s.api.PostJSON(s.on(foreign.ID, "/emails"), map[string]any{}),
		s.api.PostJSON(s.on(foreign.ID, "/duplicates"), nil),
		s.api.Get(s.on(foreign.ID, "/pdf")),
		s.api.Get(s.path("/invoices/create?from=" + itoa(foreign.ID))),
	} {
		assertAPIError(res, http.StatusNotFound, "INVOICE_NOT_FOUND")
	}
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": foreign.ID, "status": "open", "locked_at": nil, "deleted_at": nil, "note": nil})
	s.guest.AssertDatabaseMissing("invoice_payments", db.Values{"invoice_id": foreign.ID})
	s.guest.AssertDatabaseCount("invoices", 2)
}

func TestAMemberWithoutInvoicesCannotUseInvoicesThroughTheAPI(t *testing.T) {
	s := newInvoicesAPI(t)
	inv := s.create(t, nil)
	member := s.guest.Create(factories.User)
	s.guest.Create(factories.Invitation.For(&s.account).State(factories.Member(member, models.RoleWrite), onlySections(models.SectionContacts)))
	api := s.guest.WithToken(accessToken(t, s.guest, issueCredential(t, s.guest.ActingAs(&member), "Kontakty")))

	for _, res := range []*webtest.Response{
		api.Get(s.path("/invoices")),
		api.Get(s.on(inv.ID, "")),
		api.PostJSON(s.path("/invoices"), invoiceForm(s.buyer.ID, nil)),
		api.PostJSON(s.on(inv.ID, "/lock"), nil),
		api.PostJSON(s.on(inv.ID, "/payments"), map[string]any{"paid_on": "2026-11-05", "amount": "1"}),
	} {
		assertAPIError(res, http.StatusForbidden, "FORBIDDEN")
	}
	s.guest.AssertDatabaseCount("invoices", 1)
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "locked_at": nil})
}

func TestTheAPIKeepsTheLocalReceiptSeparateFromTheEuroMovement(t *testing.T) {
	s := newInvoicesAPI(t)
	bank := addBankAccount(t, s.web, map[string]any{"name": "Fio", "currency": "EUR"})
	inv := s.create(t, map[string]any{"currency": "EUR", "exchange_rate": "25", "bank_account_id": bank.ID, "lines": []any{line("Fee", "1", "100", "0")}})
	path := s.on(inv.ID, "/payments")
	payment := map[string]any{"amount": "100", "paid_on": "2026-11-05", "bank_account_id": bank.ID}
	for _, amount := range []string{"0", "-2503.50"} {
		payment["local_amount"] = amount
		assertAPIError(s.api.PostJSON(path, payment), http.StatusBadRequest, "PAYMENT_LOCAL_AMOUNT_INVALID")
	}
	s.web.AssertDatabaseCount("invoice_payments", 0)
	s.web.AssertDatabaseCount("bank_movements", 0)
	payment["local_amount"] = "2503.50"
	s.api.PostJSON(path, payment).AssertCreated().AssertJSONPath("status", "paid")
	s.web.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "local_amount": "2503.50"})
	s.web.AssertDatabaseHas("bank_movements", db.Values{"bank_account_id": bank.ID, "amount": "100"})
}

func TestTheAPIRequiresTheAmountCreditedToTheInvoicesForeignBank(t *testing.T) {
	s := newInvoicesAPI(t)
	withBankAccount(s.web)
	inv := s.create(t, map[string]any{"currency": "EUR", "exchange_rate": "25", "lines": []any{line("Fee", "1", "100", "0")}})
	path := s.on(inv.ID, "/payments")
	payment := map[string]any{"amount": "100", "paid_on": "2026-11-05"}
	assertAPIError(s.api.PostJSON(path, payment), http.StatusBadRequest, "PAYMENT_ACCOUNT_AMOUNT_REQUIRED")
	s.web.AssertDatabaseCount("invoice_payments", 0)
	payment["account_amount"] = "2503.50"
	s.api.PostJSON(path, payment).AssertCreated().AssertJSONPath("status", "paid")
	s.web.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "account_amount": "2503.50"})
	s.web.AssertDatabaseHas("bank_movements", db.Values{"amount": "2503.50"})
}

func TestAnExplicitInvoiceBankMustBelongToTheAccount(t *testing.T) {
	s := newInvoicesAPI(t)
	local := addBankAccount(t, s.web, map[string]any{"name": "Fio", "currency": "CZK"})
	foreign := addBankAccount(t, stranger(s.guest.NewBrowser()), map[string]any{"name": "KB", "currency": "CZK"})
	inv := s.create(t, nil)
	s.api.PostJSON(s.path("/invoices"), invoiceForm(s.buyer.ID, map[string]any{"bank_account_id": foreign.ID})).AssertNotFound().AssertJSONPath("error.code", "BANK_ACCOUNT_NOT_FOUND")
	s.api.PatchJSON(s.on(inv.ID, ""), map[string]any{"bank_account_id": foreign.ID}).AssertNotFound().AssertJSONPath("error.code", "BANK_ACCOUNT_NOT_FOUND")
	s.guest.AssertDatabaseCount("invoices", 1)
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "bank_account_id": local.ID})
}

func TestInvoiceAPIAcceptsFiveHundredLinesAndRejectsAnExtraLine(t *testing.T) {
	s := newInvoicesAPI(t)
	lines := make([]any, 500)
	for i := range lines {
		lines[i] = line("Service", "1", "1.25", "0")
	}
	invoice := s.create(t, map[string]any{"lines": lines})
	path := s.on(invoice.ID, "")
	lines[499] = line("Final", "1", "22.90", "0")
	s.api.PatchJSON(path, map[string]any{"lines": lines}).AssertOK().AssertJSONPath("total", "646.65")
	s.api.PatchJSON(path, map[string]any{"lines": append(lines, lines[0])}).AssertUnprocessable()
	s.api.Get(path).AssertOK().AssertJSONPath("total", "646.65")
}

func TestTheAPIDefaultsInvoicePaymentsToTheAccountDayAndOpenBalance(t *testing.T) {
	s := newInvoicesAPI(t)
	inv := s.create(t, nil)
	path := s.on(inv.ID, "/payments")
	s.guest.TravelTo(time.Date(2026, 11, 5, 23, 30, 0, 0, time.UTC))
	s.api = apiAs(t, s.apiOwner, &s.user)
	for _, field := range []string{"paid_on", "amount"} {
		s.api.PostJSON(path, map[string]any{field: nil}).AssertUnprocessable()
	}
	s.api.PostJSON(path, map[string]any{}).AssertCreated().AssertJSONPath("payments.0.paid_on", "2026-11-06").AssertJSONPath("payments.0.amount", "308.64").AssertJSONPath("status", "paid")
	s.api.PostJSON(path, map[string]any{}).AssertBadRequest().AssertJSONPath("error.code", "INVOICE_STATE_UNCHANGED")
}

func TestRegularInvoicesExcludeProformasFromSales(t *testing.T) {
	s := newInvoicesAPI(t)
	lines := []any{line("Service", "1", "100", "0")}
	advance := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "final_invoice", "lines": lines})
	list := s.path("/invoices")
	s.api.Get(list).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", float64(advance.ID))
	s.api.Get(list+"?document_type=regular").AssertOK().AssertJSONCount("data", 0)
	final := s.create(t, map[string]any{"proforma_id": advance.ID, "lines": lines})
	s.api.Get(list).AssertOK().AssertJSONCount("data", 2).AssertJSONPath("data.0.id", float64(final.ID)).AssertJSONPath("data.1.id", float64(advance.ID))
	s.api.Get(list+"?document_type=regular").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", float64(final.ID)).AssertJSONPath("data.0.total", "100.00")
	s.api.Get(list+"?document_type=proforma").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", float64(advance.ID))
	reportPage(s.web, "?year=2026&basis=issued").AssertProp("report.totals.income", "100.00")
}

func TestPaymentTaxDocumentRequiresAnApplicableRateForAnUnquotedCurrency(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	withBankAccount(s.web)
	p := s.create(t, map[string]any{
		"document_type": "proforma", "proforma_followup": "tax_document", "currency": "AED", "exchange_rate": "6",
		"lines": []any{line("Service", "1", "100", "21")},
	})
	httpclienttest.New(s.guest).Respond("https://www.cnb.cz/*", httpclienttest.Text("03 Nov 2026 #210\nCountry|Currency|Amount|Code|Rate\nEMU|euro|1|EUR|24.51\nUSA|dollar|1|USD|21.25\n")).PreventStrayRequests()
	input := map[string]any{"paid_on": "2026-11-03", "amount": "121", "account_amount": "750"}
	assertAPIError(s.api.PostJSON(s.on(p.ID, "/payments"), input), http.StatusBadRequest, "TAX_DOCUMENT_EXCHANGE_RATE_REQUIRED")
	s.guest.AssertDatabaseCount("invoices", 1)
	s.guest.AssertDatabaseCount("invoice_payments", 0)
	s.guest.AssertDatabaseCount("bank_movements", 0)
	submit(t, s.web, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "AED", "rate": "6.1", "valid_from": "2026-11-01", "valid_until": "2026-11-30"}).AssertRedirect("/settings/exchange-rates")
	paid := s.api.PostJSON(s.on(p.ID, "/payments"), input).AssertCreated().JSON[detailView]()
	if len(paid.Payments) != 1 || paid.Payments[0].TaxDocumentID == nil {
		t.Fatal("payment tax document missing")
	}
	s.web.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": p.ID, "account_amount": "750.00"})
	s.web.AssertDatabaseHas("bank_movements", db.Values{"amount": "750.00"})
	s.api.Get(s.on(*paid.Payments[0].TaxDocumentID, "")).AssertOK().AssertJSONPath("issued_on", "2026-11-05").AssertJSONPath("taxable_fulfillment_due", "2026-11-03").AssertJSONPath("exchange_rate", "6.100000").AssertJSONPath("vat_rows.0.vat_local", "128.10").AssertJSONPath("total_local", "738.10")
}

func TestInvoicePatchDistinguishesOmittedAndClearedPaymentReference(t *testing.T) {
	s := newInvoicesAPI(t)
	companyIn(t, s.guest, s.account, "DE")
	inv := s.create(t, map[string]any{"payment_reference": "4258", "currency": "EUR"})
	path := s.on(inv.ID, "")
	s.api.PatchJSON(path, map[string]any{"note": "Updated"}).AssertOK().AssertJSONPath("payment_reference", "4258")
	s.api.PatchJSON(path, map[string]any{"payment_reference": nil}).AssertOK()
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "payment_reference": nil})
}

func TestClearingACorrectionReferenceDoesNotRestoreTheOriginal(t *testing.T) {
	s := newInvoicesAPI(t)
	companyIn(t, s.guest, s.account, "DE")
	if _, err := db.Table("companies").WhereEq("account_id", s.account.ID).Update(s.guest.Context(), db.Values{"vat_mode": models.VatModeVatPayer, "vat_no": "DE123456788"}); err != nil {
		t.Fatal(err)
	}
	original := s.create(t, map[string]any{"currency": "EUR", "payment_reference": "4258", "lines": []any{line("Work", "1", "100", "0")}})
	correction := s.create(t, map[string]any{"currency": "EUR", "document_type": "correction", "corrected_invoice_id": original.ID, "note": "Rebate", "payment_reference": "3001", "lines": []any{line("Discount", "1", "-10", "0")}})
	path := s.on(correction.ID, "")
	s.api.PatchJSON(path, map[string]any{"payment_reference": nil}).AssertOK()
	s.api.PatchJSON(path, map[string]any{"private_note": "Checked"}).AssertOK()
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": correction.ID, "payment_reference": nil})
}

func TestTurnoverClassificationSurvivesUnrelatedEditsAndCanBeCleared(t *testing.T) {
	s := newInvoicesAPI(t)
	inv := s.create(t, nil)
	path := s.on(inv.ID, "")
	s.api.PatchJSON(path, map[string]any{"vat_turnover_class": "domestic_excluded"}).AssertOK().AssertJSONPath("vat_turnover_class", "domestic_excluded")
	s.api.PatchJSON(path, map[string]any{"note": "Test"}).AssertOK().AssertJSONPath("vat_turnover_class", "domestic_excluded")
	assertAPIError(s.api.PatchJSON(path, map[string]any{"vat_turnover_class": "anything", "note": "Changed"}), http.StatusUnprocessableEntity, "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.vat_turnover_class", func(m []any) bool { return len(m) == 1 })
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "vat_turnover_class": "domestic_excluded", "note": "Test"})
	s.api.PatchJSON(path, map[string]any{"vat_turnover_class": nil}).AssertOK()
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "vat_turnover_class": nil})
}

func TestTurnoverAmountFollowsItsClassificationAndNeverExceedsTheInvoice(t *testing.T) {
	s := newInvoicesAPI(t)
	inv := s.create(t, map[string]any{"lines": []any{line("Parts", "1", "100", "0")}, "vat_turnover_class": "domestic_included", "vat_turnover_amount": "45.50"})
	path := s.on(inv.ID, "")
	s.api.PatchJSON(path, map[string]any{"note": "Reviewed"}).AssertOK().AssertJSONPath("vat_turnover_amount", "45.50")
	for _, bad := range []string{"-1", "0", "100.01"} {
		assertAPIError(s.api.PatchJSON(path, map[string]any{"vat_turnover_amount": bad}), http.StatusBadRequest, "VAT_TURNOVER_AMOUNT_INVALID")
		s.guest.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "vat_turnover_amount": "45.50"})
	}
	assertAPIError(s.api.PatchJSON(path, map[string]any{"vat_turnover_amount": "12.345"}), http.StatusUnprocessableEntity, "VALIDATION_FAILED")
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "vat_turnover_amount": "45.50"})
	s.api.PatchJSON(path, map[string]any{"vat_turnover_class": "outside_cz"}).AssertOK()
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "vat_turnover_amount": nil})
}
