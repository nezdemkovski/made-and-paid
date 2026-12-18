package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mails"
	"app/models"
)

func (s invoicesAPI) offer(t *testing.T, overrides map[string]any) estimateView {
	t.Helper()
	return s.api.PostJSON(s.path("/estimates"), estimateForm(s.buyer.ID, overrides)).AssertCreated().JSON[estimateView]()
}

func (s invoicesAPI) onEstimate(id int64, p string) string {
	return s.path("/estimates/" + itoa(id) + p)
}

func TestTheAPICreatesShowsUpdatesAndTrashesAnEstimate(t *testing.T) {
	s := newInvoicesAPI(t)

	s.api.Get(s.path("/estimates/create?contact_id="+itoa(s.buyer.ID))).AssertOK().
		AssertJSONPath("contact_id", float64(s.buyer.ID)).AssertJSONPath("document_type", "estimate").AssertJSONPath("issued_on", "2026-11-05")
	created := s.api.PostJSON(s.path("/estimates"), estimateForm(s.buyer.ID, nil)).AssertCreated().
		AssertJSONPath("number", "NB2026-0001").AssertJSONPath("status", "open").AssertJSONPath("total", "8000.00").
		AssertJSONPath("expires_on", "2026-12-02").AssertJSONPath("actions.order", true)
	id := created.JSON[estimateView]().ID

	s.api.Get(s.onEstimate(id, "")).AssertOK().AssertJSONPath("lines.0.name", "Návrh loga")
	s.api.PatchJSON(s.onEstimate(id, ""), map[string]any{"order_number": "OBJ-1"}).AssertOK().
		AssertJSONPath("order_number", "OBJ-1").AssertJSONPath("lines.0.name", "Návrh loga").AssertJSONPath("issued_on", "2026-11-02")
	assertAPIError(s.api.PostJSON(s.path("/estimates"), map[string]any{"currency": "XXX"}), http.StatusUnprocessableEntity, "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.issued_on", func(m []any) bool { return len(m) == 1 })

	s.api.Delete(s.onEstimate(id, "")).AssertStatus(http.StatusNoContent)
	s.api.Get(s.path("/estimates")).AssertOK().AssertJSONPath("total", float64(0))
	assertAPIError(s.api.PostJSON(s.onEstimate(id, "/order"), nil), http.StatusBadRequest, "ESTIMATE_DELETED")
}

func TestTheAPIListsEstimatesWithThePagesAndChangeWindowFilters(t *testing.T) {
	s := newInvoicesAPI(t)
	logo := s.offer(t, nil)
	web := s.offer(t, map[string]any{"lines": []any{line("Web na míru", "1", "50000", "0")}, "document_type": "quote"})
	s.guest.TravelTo(time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC))
	s.api = s.guest.WithToken(accessToken(t, s.guest, issueCredential(t, s.web, "CLI 2")))
	s.api.PostJSON(s.onEstimate(logo.ID, "/order"), nil).AssertOK()

	s.api.Get(s.path("/estimates")).AssertOK().AssertJSONPath("total", float64(2)).AssertJSONPath("per_page", float64(40))
	s.api.Get(s.path("/estimates?status=ordered")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(logo.ID))
	s.api.Get(s.path("/estimates?filter=active")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(web.ID))
	s.api.Get(s.path("/estimates?document_type=quote")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(web.ID))
	s.api.Get(s.path("/estimates?q=míru")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(web.ID))
	s.api.Get(s.path("/estimates?number="+*web.Number)).AssertOK().AssertJSONPath("total", float64(1))
	s.api.Get(s.path("/estimates?updated_since=2026-11-10T00:00:00Z")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(logo.ID))
}

func TestTheAPIMovesAnEstimateThroughItsStatesAndIntoAnInvoice(t *testing.T) {
	s := newInvoicesAPI(t)
	e := s.offer(t, map[string]any{"order_number": "OBJ-7"})

	s.api.PostJSON(s.onEstimate(e.ID, "/sent"), nil).AssertOK().AssertJSONPath("display_status", "sent")
	s.api.PostJSON(s.onEstimate(e.ID, "/rejection"), nil).AssertOK().AssertJSONPath("status", "rejected")
	assertAPIError(s.api.PostJSON(s.onEstimate(e.ID, "/rejection"), nil), http.StatusBadRequest, "ESTIMATE_STATE_UNCHANGED")
	s.api.Delete(s.onEstimate(e.ID, "/rejection")).AssertOK().AssertJSONPath("status", "open")
	s.api.PostJSON(s.onEstimate(e.ID, "/order"), nil).AssertOK().AssertJSONPath("status", "ordered").AssertJSONPath("actions.invoice", true)
	s.api.Delete(s.onEstimate(e.ID, "/order")).AssertOK().AssertJSONPath("status", "open")
	s.api.PostJSON(s.onEstimate(e.ID, "/order"), nil).AssertOK()
	s.guest.AssertDatabaseHas("events", db.Values{"account_id": s.account.ID, "estimate_id": e.ID, "name": string(models.EventEstimateOrdered)})

	values := s.api.Get(s.path("/invoices/create?estimate_id="+itoa(e.ID))).AssertOK().
		AssertJSONPath("estimate_id", float64(e.ID)).AssertJSONPath("contact_id", float64(s.buyer.ID)).
		AssertJSONPath("order_number", "OBJ-7").AssertJSONPath("lines.0.name", "Návrh loga").JSON[map[string]any]()
	inv := s.api.PostJSON(s.path("/invoices"), values).AssertCreated().AssertJSONPath("estimate_id", float64(e.ID)).JSON[invoiceView]()

	s.api.Get(s.onEstimate(e.ID, "")).AssertOK().
		AssertJSONPath("status", "invoiced").AssertJSONPath("invoice_id", float64(inv.ID)).AssertJSONPath("invoice_number", "2026-0001")
}

func TestTheAPIEmailsAndPrintsAnEstimate(t *testing.T) {
	s := newInvoicesAPI(t)
	emails := mailtest.New(s.guest)
	httpclienttest.New(s.guest).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake"))
	e := s.offer(t, nil)

	s.api.PostJSON(s.onEstimate(e.ID, "/emails"), map[string]any{"cc": "sef@example.com"}).AssertCreated().
		AssertJSONPath("kind", "estimate").AssertJSONPath("status", "sent").AssertJSONPath("to", "klient@example.com").
		AssertJSONPath("cc", "sef@example.com")
	emails.AssertSent(func(_ mails.Document, email *mail.Email) bool {
		return email.HasTo("klient@example.com") && email.HasCC("sef@example.com") && strings.Contains(email.Text, "/public/estimates/"+e.Token)
	})
	assertAPIError(s.api.PostJSON(s.onEstimate(e.ID, "/emails"), map[string]any{"body": ""}), http.StatusUnprocessableEntity, "VALIDATION_FAILED")

	res := s.api.Get(s.onEstimate(e.ID, "/pdf")).AssertOK().AssertHeader("Content-Type", "application/pdf")
	if string(res.Body) != "%PDF-1.7 fake" {
		t.Fatalf("body %q", res.Body)
	}
}

func TestTheAPIKeepsEstimatesWithinTheirAccount(t *testing.T) {
	s := newInvoicesAPI(t)
	foreignWeb, _ := strangerWithAccount(s.guest)
	foreign := offer(t, foreignWeb, estimateForm(asseco(t, foreignWeb).ID, nil))
	s.offer(t, nil)

	s.api.Get(s.path("/estimates")).AssertOK().AssertJSONPath("total", float64(1))
	for _, res := range []*webtest.Response{
		s.api.Get(s.onEstimate(foreign.ID, "")),
		s.api.PatchJSON(s.onEstimate(foreign.ID, ""), map[string]any{"order_number": "cizí"}),
		s.api.Delete(s.onEstimate(foreign.ID, "")),
		s.api.PostJSON(s.onEstimate(foreign.ID, "/order"), nil),
		s.api.PostJSON(s.onEstimate(foreign.ID, "/rejection"), nil),
		s.api.PostJSON(s.onEstimate(foreign.ID, "/sent"), nil),
		s.api.PostJSON(s.onEstimate(foreign.ID, "/emails"), map[string]any{}),
		s.api.Get(s.onEstimate(foreign.ID, "/pdf")),
		s.api.Get(s.path("/estimates/create?from=" + itoa(foreign.ID))),
		s.api.Get(s.path("/invoices/create?estimate_id=" + itoa(foreign.ID))),
	} {
		assertAPIError(res, http.StatusNotFound, "ESTIMATE_NOT_FOUND")
	}
	s.guest.AssertDatabaseHas("estimates", db.Values{"id": foreign.ID, "status": "open", "order_number": nil, "deleted_at": nil, "sent_at": nil})
	s.guest.AssertDatabaseCount("email_messages", 0)
}

func TestAMemberWithoutInvoicesCannotUseEstimatesThroughTheAPI(t *testing.T) {
	s := newInvoicesAPI(t)
	e := s.offer(t, nil)
	member := s.guest.Create(factories.User)
	s.guest.Create(factories.Invitation.For(&s.account).State(factories.Member(member, models.RoleWrite), onlySections(models.SectionContacts)))
	api := s.guest.WithToken(accessToken(t, s.guest, issueCredential(t, s.guest.ActingAs(&member), "Kontakty")))

	for _, res := range []*webtest.Response{
		api.Get(s.path("/estimates")),
		api.Get(s.path("/estimates/create")),
		api.Get(s.onEstimate(e.ID, "")),
		api.PostJSON(s.path("/estimates"), estimateForm(s.buyer.ID, nil)),
		api.PatchJSON(s.onEstimate(e.ID, ""), map[string]any{"order_number": "OBJ-1"}),
		api.Delete(s.onEstimate(e.ID, "")),
		api.PostJSON(s.onEstimate(e.ID, "/order"), nil),
		api.Get(s.onEstimate(e.ID, "/pdf")),
	} {
		assertAPIError(res, http.StatusForbidden, "FORBIDDEN")
	}
	s.guest.AssertDatabaseCount("estimates", 1)
	s.guest.AssertDatabaseHas("estimates", db.Values{"id": e.ID, "status": "open", "order_number": nil, "deleted_at": nil})
}

func TestAReadOnlyMemberReadsEstimatesButCannotChangeThemThroughTheAPI(t *testing.T) {
	s := newInvoicesAPI(t)
	e := s.offer(t, nil)
	reader := s.guest.Create(factories.User)
	s.guest.Create(factories.Invitation.For(&s.account).State(factories.Member(reader, models.RoleRead), onlySections(models.SectionInvoices)))
	api := s.guest.WithToken(accessToken(t, s.guest, issueCredential(t, s.guest.ActingAs(&reader), "Čtenář")))

	api.Get(s.path("/estimates")).AssertOK().AssertJSONPath("total", float64(1))
	api.Get(s.onEstimate(e.ID, "")).AssertOK()
	for _, res := range []*webtest.Response{
		api.PostJSON(s.path("/estimates"), estimateForm(s.buyer.ID, nil)),
		api.PatchJSON(s.onEstimate(e.ID, ""), map[string]any{"order_number": "OBJ-1"}),
		api.Delete(s.onEstimate(e.ID, "")),
		api.PostJSON(s.onEstimate(e.ID, "/rejection"), nil),
	} {
		assertAPIError(res, http.StatusForbidden, "FORBIDDEN")
	}
	s.guest.AssertDatabaseCount("estimates", 1)
	s.guest.AssertDatabaseHas("estimates", db.Values{"id": e.ID, "status": "open", "order_number": nil, "deleted_at": nil})
}

func TestNonpayerEstimateKeepsExplicitVatAcrossEditsCopiesAndPrint(t *testing.T) {
	s := newInvoicesAPI(t)
	s.web.Get("/estimates/create").AssertProp("values.lines.0.vat_rate", "0").AssertProp("documentDefaults.vat_payer", false)
	created := s.api.PostJSON(s.path("/estimates"), estimateForm(s.buyer.ID, map[string]any{"lines": []any{line("Service", "1", "100", "21")}})).
		AssertCreated().AssertJSONPath("total", "121.00").AssertJSONPath("vat_total", "21.00").JSON[estimateView]()
	s.api.PatchJSON(s.onEstimate(created.ID, ""), map[string]any{"order_number": "TEST"}).AssertOK().AssertJSONPath("total", "121.00")
	path := "/estimates/" + itoa(created.ID)
	s.web.Get(path+"/edit").AssertOK().AssertProp("values.lines.0.vat_rate", "21")
	s.web.Get("/estimates/create?from="+itoa(created.ID)).AssertOK().AssertProp("values.lines.0.vat_rate", "21")
	s.web.Get(path + "/html").AssertOK().AssertSee("121,00 Kč")
}
