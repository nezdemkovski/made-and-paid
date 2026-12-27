package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

type estimateView struct {
	ID            int64   `json:"id"`
	Number        *string `json:"number"`
	Token         string  `json:"token"`
	Status        string  `json:"status"`
	DisplayStatus string  `json:"display_status"`
}

func mixedRateLines() []any {
	return []any{
		line("Služba A", "3", "1000", "21"), line("Služba B", "2", "250.555", "12"),
		line("Kniha", "1", "99.9", "0"), line("Sleva", "1", "-100", "21"),
	}
}

func estimateForm(contactID int64, overrides map[string]any) map[string]any {
	form := map[string]any{
		"contact_id": contactID,
		"issued_on":  "2026-11-02",
		"lines":      []any{line("Návrh loga", "1", "8000", "0")},
	}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func offer(t *testing.T, client *laraveltest.Client, form map[string]any) estimateView {
	t.Helper()
	return offered(t, client, form).Prop[estimateView]("estimate")
}

func offered(t *testing.T, client *laraveltest.Client, form map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client, http.MethodPost, "/estimates", form).
		AssertRedirectContains("/estimates/").AssertInertia("Estimates/Show").AssertFlash("toast.code", "ESTIMATE_CREATED")
}

func estimatePage(client *laraveltest.Client, id int64) *webtest.Response {
	return client.Get("/estimates/" + itoa(id)).AssertOK().AssertInertia("Estimates/Show")
}

func estimateList(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/estimates" + query).AssertOK().AssertInertia("Estimates/Index")
}

func onEstimate(t *testing.T, client *laraveltest.Client, method string, id int64, path string, code string) *webtest.Response {
	t.Helper()
	return submit(t, client, method, "/estimates/"+itoa(id)+path, nil).
		AssertRedirect("/estimates/"+itoa(id)).AssertInertia("Estimates/Show").AssertFlash("toast.code", code)
}

func refusedOnEstimate(t *testing.T, client *laraveltest.Client, method string, id int64, path string, code string) *webtest.Response {
	t.Helper()
	from := client.From("/estimates/" + itoa(id))
	return assertFlashedError(submit(t, from, method, "/estimates/"+itoa(id)+path, nil), code)
}

func TestAnEstimateIsNumberedValidForAMonthAndChargesVatForANonPayer(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	buyer := asseco(t, client)

	e := offered(t, client, estimateForm(buyer.ID, map[string]any{"lines": mixedRateLines()})).
		AssertProp("estimate.number", "NB2026-0001").
		AssertProp("estimate.status", "open").
		AssertProp("estimate.display_status", "open").
		AssertProp("estimate.document_type", "estimate").
		AssertProp("estimate.expires_on", "2026-12-02").
		AssertProp("estimate.status_date", "2026-11-02").
		AssertProp("estimate.supplier.name", account.Name).
		AssertProp("estimate.supplier.vat_payer", false).
		AssertProp("estimate.client.name", "Asseco Central Europe, a.s.").
		AssertProp("estimate.lines.0.vat_rate", "21").
		AssertProp("estimate.vat_rows.0.base", "2900.00").AssertProp("estimate.vat_rows.0.vat", "609.00").
		AssertProp("estimate.vat_rows.1.base", "501.11").AssertProp("estimate.vat_rows.1.vat", "60.13").
		AssertProp("estimate.line_summaries.1.amount", "501.11").
		AssertProp("estimate.total", "4170.14").AssertProp("estimate.total_local", "4170.14").
		AssertProp("estimate.actions.order", true).AssertProp("estimate.actions.mark_as_sent", true).AssertProp("estimate.actions.invoice", false).
		AssertProp("estimate.related", []any{}).
		Prop[estimateView]("estimate")

	estimatePage(client, e.ID).AssertProp("estimate.public_url", "http://example.com/public/estimates/"+e.Token)
	offer(t, client, estimateForm(buyer.ID, nil))
	estimateList(client, "?q=0002").AssertProp("estimates.total", 1).AssertProp("estimates.data.0.number", "NB2026-0002")
}

func TestEstimatesRoundTotalsAndTakeVatOutOfGrossPrices(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)

	offered(t, client, estimateForm(buyer.ID, map[string]any{"lines": mixedRateLines(), "round_total": true})).
		AssertProp("estimate.rounding", "-0.14").AssertProp("estimate.total", "4170.00")
	offered(t, client, estimateForm(buyer.ID, map[string]any{"lines": mixedRateLines(), "vat_price_mode": "from_total_with_vat"})).
		AssertProp("estimate.vat_rows.1.base", "447.42").AssertProp("estimate.vat_rows.1.vat", "53.69").AssertProp("estimate.total", "3501.01")
	offered(t, client, estimateForm(buyer.ID, map[string]any{"lines": mixedRateLines(), "vat_price_mode": "from_total_with_vat", "round_total": true})).
		AssertProp("estimate.rounding", "-0.01").AssertProp("estimate.total", "3501.00")
}

func TestADraftEstimateNeedsNoClientAndIsNumberedWhenIssued(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)

	draft := offered(t, client, map[string]any{"draft": true, "issued_on": "2026-11-02", "lines": []any{}}).
		AssertProp("estimate.number", nil).AssertProp("estimate.display_status", "draft").AssertProp("estimate.actions.order", false).
		Prop[estimateView]("estimate")
	submit(t, client.From("/estimates/create"), http.MethodPost, "/estimates", map[string]any{"issued_on": "2026-11-02", "lines": []any{}}).
		AssertRedirectBackWithErrors("contact_id")
	refusedOnEstimate(t, client, http.MethodPost, draft.ID, "/order", "ESTIMATE_DRAFT")
	estimateList(client, "").AssertProp("estimates.total", 0)

	submit(t, client, http.MethodPut, "/estimates/"+itoa(draft.ID), estimateForm(buyer.ID, map[string]any{"draft": false})).
		AssertRedirect("/estimates/"+itoa(draft.ID)).AssertFlash("toast.code", "ESTIMATE_SAVED").
		AssertProp("estimate.number", "NB2026-0001").AssertProp("estimate.draft", false).AssertProp("estimate.client.name", "Asseco Central Europe, a.s.")
}

func TestAnEstimatesChosenNumberMustBeFreeAndTheSeriesSkipsIt(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	offer(t, client, estimateForm(buyer.ID, map[string]any{"number": "NB2026-0001"}))

	submit(t, client.From("/estimates/create"), http.MethodPost, "/estimates", estimateForm(buyer.ID, map[string]any{"number": "NB2026-0001"})).
		AssertRedirectBackWithErrors("number")
	offered(t, client, estimateForm(buyer.ID, nil)).AssertProp("estimate.number", "NB2026-0002")
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"number": "NB2026-0003"}))
	offered(t, client, estimateForm(buyer.ID, nil)).AssertProp("estimate.number", "NB2026-0003")
}

func TestAnEstimateMovesThroughItsStates(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	buyer := asseco(t, client)
	e := offer(t, client, estimateForm(buyer.ID, nil))

	onEstimate(t, client, http.MethodPost, e.ID, "/order", "ESTIMATE_ORDERED").
		AssertProp("estimate.status", "ordered").AssertProp("estimate.display_status", "ordered").
		AssertProp("estimate.actions.cancel_order", true).AssertProp("estimate.actions.invoice", true).AssertProp("estimate.actions.reject", false)
	refusedOnEstimate(t, client, http.MethodPost, e.ID, "/order", "ESTIMATE_STATE_UNCHANGED")
	onEstimate(t, client, http.MethodDelete, e.ID, "/order", "ESTIMATE_ORDER_CANCELLED").
		AssertProp("estimate.status", "open").AssertProp("estimate.ordered_at", nil)

	onEstimate(t, client, http.MethodPost, e.ID, "/rejection", "ESTIMATE_REJECTED").AssertProp("estimate.display_status", "rejected").
		AssertProp("estimate.actions.email", false).AssertProp("estimate.actions.undo_reject", true)
	refusedOnEstimate(t, client, http.MethodPost, e.ID, "/rejection", "ESTIMATE_STATE_UNCHANGED")
	refusedOnEstimate(t, client, http.MethodPost, e.ID, "/order", "ESTIMATE_STATE_UNCHANGED")
	onEstimate(t, client, http.MethodDelete, e.ID, "/rejection", "ESTIMATE_REJECTION_UNDONE").
		AssertProp("estimate.status", "open").AssertProp("estimate.rejected_at", nil)

	onEstimate(t, client, http.MethodPost, e.ID, "/sent", "ESTIMATE_SENT").
		AssertProp("estimate.display_status", "sent").AssertProp("estimate.actions.mark_as_sent", false)
	refusedOnEstimate(t, client, http.MethodPost, e.ID, "/sent", "ESTIMATE_STATE_UNCHANGED")

	submit(t, client, http.MethodDelete, "/estimates/"+itoa(e.ID), nil).
		AssertRedirect("/estimates").AssertInertia("Estimates/Index").AssertFlash("toast.code", "ESTIMATE_TRASHED")
	refusedOnEstimate(t, client, http.MethodPost, e.ID, "/order", "ESTIMATE_DELETED")
}

func TestAnEstimatePastItsValidityIsExpired(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	old := offer(t, client, estimateForm(buyer.ID, map[string]any{"issued_on": "2026-10-24", "expires_on": "2026-12-02"}))
	offer(t, client, estimateForm(buyer.ID, map[string]any{"issued_on": "2026-12-01"}))

	estimatePage(client, old.ID).AssertProp("estimate.display_status", "expired").AssertProp("estimate.status_date", "2026-12-02")
	estimateList(client, "?filter=expired").AssertProp("estimates.total", 1).AssertProp("estimates.data.0.id", old.ID)
	estimateList(client, "?filter=active").AssertProp("estimates.total", 1).AssertProp("estimates.data.0.expires_on", "2027-01-01")
}

func TestEstimatesAreFilteredSortedSummedAndOtherAccountsAreHidden(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	ordered := offer(t, client, estimateForm(buyer.ID, map[string]any{"issued_on": "2026-11-20"}))
	onEstimate(t, client, http.MethodPost, ordered.ID, "/order", "ESTIMATE_ORDERED")
	offer(t, client, estimateForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "currency": "EUR", "exchange_rate": "25", "lines": []any{line("Logo", "1", "100", "0")}}))
	offer(t, client, estimateForm(buyer.ID, map[string]any{"issued_on": "2024-01-10", "lines": []any{line("Staré", "1", "1", "0")}}))
	foreign := stranger(client)
	alien := offer(t, foreign, estimateForm(addContact(t, foreign, map[string]any{"name": "Cizí"}).ID, nil))

	estimateList(client, "").AssertProp("estimates.total", 3).AssertProp("estimates.data.0.issued_on", "2026-12-01").
		AssertProp("estimates.data.0.client_name", "Asseco Central Europe, a.s.").AssertProp("filterOptions.0", "all").
		AssertProp("summary.all.count", 2).AssertProp("summary.all.amount", "10500.00").
		AssertProp("summary.active.count", 1).AssertProp("summary.active.amount", "2500.00").
		AssertProp("summary.ordered.count", 1).AssertProp("summary.ordered.amount", "8000.00").
		AssertProp("summary.expired.count", 0).AssertProp("summary.rejected.count", 0)
	estimateList(client, "?sort=issued&order=asc").AssertProp("estimates.data.0.issued_on", "2024-01-10")
	estimateList(client, "?filter=ordered").AssertProp("estimates.total", 1).AssertProp("estimates.data.0.id", ordered.ID)
	estimateList(client, "?q=logo").AssertProp("estimates.total", 1)
	estimateList(client, "?filter=nonsense").AssertProp("estimates.total", 3)

	path := "/estimates/" + itoa(alien.ID)
	assertErrorPage(client.Get(path), http.StatusNotFound)
	assertErrorPage(client.Get(path+"/edit"), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPut, path, estimateForm(buyer.ID, nil)), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodDelete, path, nil), http.StatusNotFound)
	assertErrorPage(submit(t, client, http.MethodPost, path+"/order", nil), http.StatusNotFound)
	client.GetJSON(path + "/html").AssertNotFound()
	assertErrorPage(submit(t, client, http.MethodPut, "/trashed-estimates/"+itoa(alien.ID), nil), http.StatusNotFound)
	assertErrorPage(client.Get("/estimates/create?from="+itoa(alien.ID)), http.StatusNotFound)
	estimateList(foreign, "").AssertProp("estimates.total", 1)
	estimatePage(foreign, alien.ID).AssertProp("estimate.deleted_at", nil).AssertProp("estimate.status", "open").AssertProp("estimate.lines.0.name", "Návrh loga")
}

func TestANewEstimateStartsFromTheSettingsOrACopy(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)

	client.Get("/estimates/create").AssertOK().AssertInertia("Estimates/Create").
		AssertProp("values.issued_on", "2026-12-03").AssertProp("values.currency", "CZK").AssertProp("values.document_type", "estimate").
		AssertProp("values.lines.0.quantity", "1").AssertProp("values.lines.0.vat_rate", "0").AssertProp("values.contact_id", nil).
		AssertProp("contacts.0.name", "Asseco Central Europe, a.s.").AssertProp("documentTypes.1", "quote").AssertPropMissing("preview")
	client.Get("/estimates/create?contact_id="+itoa(buyer.ID)).AssertProp("values.contact_id", buyer.ID)

	src := offer(t, client, estimateForm(buyer.ID, map[string]any{"document_type": "quote", "currency": "EUR", "exchange_rate": "25"}))
	client.Get("/estimates/create?from="+itoa(src.ID)).AssertProp("values.document_type", "quote").AssertProp("values.currency", "EUR").
		AssertProp("values.lines.0.name", "Návrh loga").AssertProp("values.contact_id", buyer.ID).AssertProp("values.issued_on", "2026-12-03")
}

func TestTheEstimatePreviewCalculatesWithoutStoringOrNumbering(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)

	lookUpOnForm(client, "/estimates/create", "preview", estimateForm(buyer.ID, map[string]any{"lines": mixedRateLines(), "round_total": true})).
		AssertProp("preview.subtotal", "3501.01").AssertProp("preview.rounding", "-0.14").AssertProp("preview.total", "4170.00").
		AssertProp("preview.line_amounts.0", "3000.00").AssertProp("preview.expires_on", "2026-12-02").AssertPropMissing("values")
	invalid := lookUpOnForm(client, "/estimates/create", "preview", estimateForm(buyer.ID, map[string]any{"issued_on": "2. 11. 2026"})).
		AssertProp("preview.error.code", "DOCUMENT_INVALID")
	if messages := invalid.Prop[[]string]("preview.errors.issued_on"); len(messages) != 1 {
		t.Fatalf("issued_on errors: %v", messages)
	}
	lookUpOnForm(client, "/estimates/create", "preview", estimateForm(addContact(t, stranger(client), map[string]any{"name": "Cizí"}).ID, nil)).AssertProp("preview.error.code", "CLIENT_NOT_FOUND")
	lookUpOnForm(client, "/estimates/create", "nextNumber", map[string]any{"issued_on": "2026-12-03"}).
		AssertProp("nextNumber.number", "NB2026-0001")

	client.AssertDatabaseCount("estimates", 0)
	e := offer(t, client, estimateForm(buyer.ID, nil))
	estimateList(client, "?q=NB2026-0001").AssertProp("estimates.total", 1)

	edit := "/estimates/" + itoa(e.ID) + "/edit"
	client.Get(edit).AssertOK().AssertInertia("Estimates/Edit").AssertProp("estimate.number", "NB2026-0001").AssertProp("currencies.0", "CZK")
	lookUpOnForm(client, edit, "preview", estimateForm(buyer.ID, map[string]any{"lines": []any{line("Víc", "2", "100", "0")}})).
		AssertProp("preview.total", "200.00").AssertProp("preview.expires_on", "2026-12-02")
	lookUpOnForm(client, "/estimates/create", "nextNumber", map[string]any{"issued_on": "2026-12-03"}).
		AssertProp("nextNumber.number", "NB2026-0002")
	alienSeries := seriesOf(stranger(client), "estimate")[0]
	lookUpOnForm(client, "/estimates/create", "nextNumber", map[string]any{"number_series_id": alienSeries.ID}).
		AssertProp("nextNumber.error.code", "NUMBER_SERIES_NOT_FOUND")
	client.AssertDatabaseHas("estimates", db.Values{"id": e.ID, "total": "8000.00"})
	assertErrorPage(stranger(client).Get(edit), http.StatusNotFound)
}

func TestAnOrderedEstimateBecomesAnInvoice(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	e := offer(t, client, estimateForm(buyer.ID, map[string]any{"order_number": "OBJ-7"}))
	onEstimate(t, client, http.MethodPost, e.ID, "/order", "ESTIMATE_ORDERED")

	prefill := client.Get("/invoices/create?estimate_id="+itoa(e.ID)).AssertOK().
		AssertProp("values.estimate_id", e.ID).AssertProp("values.contact_id", buyer.ID).
		AssertProp("values.lines.0.name", "Návrh loga").AssertProp("values.order_number", "OBJ-7").Prop[map[string]any]("values")
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"estimate_id": prefill["estimate_id"], "lines": prefill["lines"]}))

	estimatePage(client, e.ID).
		AssertProp("estimate.status", "invoiced").AssertProp("estimate.display_status", "invoiced").
		AssertProp("estimate.invoice_id", inv.ID).AssertProp("estimate.invoice_number", "2026-0001").AssertProp("estimate.invoice_document_type", "invoice").
		AssertProp("estimate.related.0.id", inv.ID).AssertProp("estimate.related.0.description", "Návrh loga").AssertProp("estimate.related.0.total", "8000.00").
		AssertProp("estimate.actions.invoice", false).AssertProp("estimate.actions.cancel_order", false)
	invoicePage(client, inv.ID).AssertProp("invoice.estimate_id", e.ID)
}

func TestAnEstimateIsInvoicedOnlyWhenTheDraftInvoiceIsIssued(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	e := offer(t, client, estimateForm(buyer.ID, nil))

	draft := issue(t, client, invoiceForm(buyer.ID, map[string]any{"estimate_id": e.ID, "draft": true}))
	estimatePage(client, e.ID).AssertProp("estimate.status", "open").AssertProp("estimate.related", []any{})

	onInvoice(t, client, http.MethodPut, draft.ID, "", invoiceForm(buyer.ID, map[string]any{"draft": false})).AssertProp("invoice.estimate_id", e.ID)
	estimatePage(client, e.ID).AssertProp("estimate.status", "invoiced").AssertProp("estimate.invoice_id", draft.ID)
}

func TestAnInvoiceCannotPointToAnotherAccountsEstimate(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	foreign := stranger(client)
	alien := offer(t, foreign, estimateForm(addContact(t, foreign, map[string]any{"name": "Cizí"}).ID, nil))

	assertErrorPage(submit(t, client, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"estimate_id": alien.ID})), http.StatusNotFound)
	assertErrorPage(client.Get("/invoices/create?estimate_id="+itoa(alien.ID)), http.StatusNotFound)
	client.AssertDatabaseCount("invoices", 0)
	estimatePage(foreign, alien.ID).AssertProp("estimate.status", "open")
}

func TestADeletedEstimateGoesToTheTrashAndBack(t *testing.T) {
	client, account := ownerClient(t)
	buyer := asseco(t, client)
	e := offer(t, client, estimateForm(buyer.ID, nil))
	kept := client.Create(factories.Estimate.For(&account))
	path := "/estimates/" + itoa(e.ID)
	trashed := "/trashed-estimates/" + itoa(e.ID)
	from := client.From("/trashed-estimates")

	assertFlashedError(submit(t, from, http.MethodPut, trashed, nil), "ESTIMATE_NOT_DELETED")
	assertFlashedError(submit(t, from, http.MethodDelete, trashed, nil), "ESTIMATE_NOT_DELETED")
	submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/estimates").AssertFlash("toast.code", "ESTIMATE_TRASHED")
	estimateList(client, "").AssertProp("estimates.total", 1).AssertProp("estimates.data.0.id", kept.ID)
	client.Get("/trashed-estimates").AssertOK().AssertInertia("TrashedEstimates/Index").
		AssertProp("estimates.total", 1).AssertProp("estimates.data.0.id", e.ID)
	if first := client.Get("/trashed-estimates?q=offer").AssertOK().Prop[string]("estimates.first_page_url"); !strings.Contains(first, "q=offer") {
		t.Errorf("the trash's page links drop the query: %s", first)
	}
	assertFlashedError(submit(t, client.From(path), http.MethodPut, path, estimateForm(buyer.ID, nil)), "ESTIMATE_DELETED")
	client.Get(path+"/edit").AssertRedirect(path).AssertInertia("Estimates/Show").AssertFlash("error.code", "ESTIMATE_DELETED")

	submit(t, client, http.MethodPut, trashed, nil).AssertRedirect(path).AssertFlash("toast.code", "ESTIMATE_RESTORED").
		AssertProp("estimate.deleted_at", nil)
	submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/estimates")
	submit(t, client, http.MethodDelete, trashed, nil).AssertRedirect("/trashed-estimates").AssertFlash("toast.code", "ESTIMATE_DELETED")
	client.AssertDatabaseMissing("estimates", db.Values{"id": e.ID})
}

func TestEstimatesNeedTheInvoicesSection(t *testing.T) {
	client, account := ownerClient(t)
	buyer := asseco(t, client)
	e := offer(t, client, estimateForm(buyer.ID, nil))

	reader := joined(client, account, models.RoleRead)
	estimatePage(reader, e.ID)
	assertErrorPage(submit(t, reader, http.MethodPost, "/estimates", estimateForm(buyer.ID, nil)), http.StatusForbidden)
	assertErrorPage(submit(t, reader, http.MethodPost, "/estimates/"+itoa(e.ID)+"/order", nil), http.StatusForbidden)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionExpenses)))
	writer := client.ActingAs(&user)
	assertErrorPage(writer.Get("/estimates"), http.StatusForbidden)
	assertErrorPage(submit(t, writer, http.MethodPost, "/estimates", estimateForm(buyer.ID, nil)), http.StatusForbidden)
	client.AssertDatabaseCount("estimates", 1)
	estimatePage(client, e.ID).AssertProp("estimate.status", "open")
}

func TestAnIssuedEstimateIsPublicByItsTokenAndTheClientsVisitIsRecorded(t *testing.T) {
	client, guest, _ := ownerAndGuest(t)
	buyer := asseco(t, client)
	e := offer(t, client, estimateForm(buyer.ID, map[string]any{"private_note": "Jen pro nás"}))
	if len(e.Token) != 32 {
		t.Fatalf("new estimate token has length %d, want 32", len(e.Token))
	}
	draft := offer(t, client, map[string]any{"draft": true, "issued_on": "2026-11-02", "lines": []any{}})
	trashed := offer(t, client, estimateForm(buyer.ID, nil))
	submit(t, client, http.MethodDelete, "/estimates/"+itoa(trashed.ID), nil).AssertRedirect("/estimates")

	publicEstimate(client, e.Token)
	estimatePage(client, e.ID).AssertProp("estimate.viewed_at", nil)
	publicEstimate(guest, e.Token).
		AssertProp("estimate.number", "NB2026-0001").
		AssertProp("estimate.lines.0.name", "Návrh loga").
		AssertProp("estimate.private_note", nil).
		AssertProp("attachments", []any{})
	if viewed := estimatePage(client, e.ID).Prop[*string]("estimate.viewed_at"); viewed == nil {
		t.Fatal("the client's visit is not recorded")
	}
	estimateList(client, "?q=0001").AssertProp("estimates.data.0.viewed", true)

	const previousToken = "abCD_12-xy"
	if _, err := db.Table("estimates").WhereEq("id", e.ID).Update(client.Context(), db.Values{"token": previousToken}); err != nil {
		t.Fatal(err)
	}
	publicEstimate(guest, previousToken).AssertProp("estimate.number", "NB2026-0001")

	for _, token := range []string{draft.Token, trashed.Token, "nonexistent"} {
		assertErrorPage(guest.Get("/public/estimates/"+token), http.StatusNotFound)
		for _, path := range []string{"", "/pdf", "/html"} {
			guest.GetJSON("/public/estimates/"+token+path).AssertNotFound().AssertJSONPath("code", "ESTIMATE_NOT_FOUND")
		}
	}
}

func TestTheEstimateIsPrintedWithItsValidityAndWithoutPaymentDetails(t *testing.T) {
	client, _ := ownerClient(t)
	withBankAccount(client)
	buyer := asseco(t, client)
	e := offer(t, client, estimateForm(buyer.ID, map[string]any{"order_number": "OBJ-7"}))
	quote := offer(t, client, estimateForm(buyer.ID, map[string]any{"document_type": "quote", "language": "en"}))

	html := string(client.Get("/estimates/"+itoa(e.ID)+"/html").AssertOK().AssertHeader("Content-Type", "text/html; charset=utf-8").Body)
	for _, want := range []string{"Nabídka NB2026-0001", "Platí do", "02. 12. 2026", "Číslo objednávky", "OBJ-7", "Asseco Central Europe, a.s.", "8 000,00 Kč"} {
		if !strings.Contains(html, want) {
			t.Errorf("the estimate HTML lacks %q", want)
		}
	}
	for _, unwanted := range []string{"Variabilní symbol", "Datum splatnosti", "Způsob platby", "2001234567/2010", `class="qr"`} {
		if strings.Contains(html, unwanted) {
			t.Errorf("the estimate HTML shows %q", unwanted)
		}
	}
	if english := string(client.Get("/public/estimates/" + quote.Token + "/html").AssertOK().Body); !strings.Contains(english, "Quote NB2026-0002") || !strings.Contains(english, "Valid until") {
		t.Error("a quote in English is titled Quote and valid until")
	}

	pdfs := httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake")).PreventStrayRequests()
	client.Get("/estimates/"+itoa(e.ID)+"/pdf").AssertOK().
		AssertHeader("Content-Type", "application/pdf").AssertHeader("Content-Disposition", `inline; filename="moje-firma-NB2026-0001.pdf"`)
	client.Get("/public/estimates/"+e.Token+"/pdf?download=1").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="moje-firma-NB2026-0001.pdf"`)
	pdfs.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasFile("files", "index.html") && strings.Contains(string(req.Files[0].Contents), "Nabídka NB2026-0001")
	})
}

func publicEstimate(client *laraveltest.Client, token string) *webtest.Response {
	return client.Get("/public/estimates/" + token).AssertOK().AssertInertia("PublicEstimates/Show")
}
