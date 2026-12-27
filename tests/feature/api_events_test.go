package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/listeners"
	"app/models"
	"app/support/webhooks"
)

type eventsAPI struct {
	apiOwner
	api  *laraveltest.Client
	base string
}

func newEventsAPI(t *testing.T) eventsAPI {
	t.Helper()
	o := newAPIOwner(t)
	token := issueAPIToken(t, o.web, "Napojení")
	return eventsAPI{apiOwner: o, api: o.guest.WithToken(token), base: "/api/accounts/" + itoa(o.account.ID)}
}

func (e eventsAPI) logEvent(t *testing.T, name models.EventName, refs actions.EventRefs) {
	t.Helper()
	if err := actions.LogEvent(e.guest.Context(), e.account.ID, name, refs); err != nil {
		t.Fatal(err)
	}
}

func apiEventNames(res *webtest.Response) []string {
	type row struct {
		Name string `json:"name"`
	}
	names := []string{}
	for _, r := range res.JSON[struct {
		Data []row `json:"data"`
	}]().Data {
		names = append(names, r.Name)
	}
	return names
}

func assertNames(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestTheAPIListsTheEventLogSinceAMomentAndThePaymentsAlone(t *testing.T) {
	e := newEventsAPI(t)
	e.guest.TravelTo(time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC))
	contact := asseco(t, e.web)
	e.logEvent(t, models.EventInvoiceCreated, actions.EventRefs{ContactID: &contact.ID})
	e.guest.TravelTo(time.Date(2026, 11, 22, 9, 0, 0, 0, time.UTC))
	e.logEvent(t, models.EventInvoicePaid, actions.EventRefs{ContactID: &contact.ID})
	e.logEvent(t, models.EventExpenseCreated, actions.EventRefs{})

	all := e.api.Get(e.base+"/events").AssertOK().AssertJSONPath("per_page", float64(40)).AssertJSONPath("total", float64(4))
	assertNames(t, apiEventNames(all), "expense_created", "invoice_paid", "invoice_created", "contact_created")
	all.AssertJSONPath("data.1.contact_id", float64(contact.ID)).AssertJSONPath("data.1.contact_name", contact.Name).
		AssertJSONPath("data.1.created_at", "2026-11-22T09:00:00Z")

	assertNames(t, apiEventNames(e.api.Get(e.base+"/events?since=2026-11-21T00:00:00%2B01:00").AssertOK()), "expense_created", "invoice_paid")
	assertNames(t, apiEventNames(e.api.Get(e.base+"/events?category=payments").AssertOK()), "invoice_paid")
	assertNames(t, apiEventNames(e.api.Get(e.base+"/events?contact_id="+itoa(contact.ID)+"&since=2026-11-21T00:00:00Z").AssertOK()), "invoice_paid")
	assertNames(t, apiEventNames(e.api.Get(e.base+"/events?category=deleted").AssertOK()))
}

func TestTheAPIPagesTheEventLogFortyAtATimeKeepingItsFilters(t *testing.T) {
	e := newEventsAPI(t)
	for range 41 {
		e.logEvent(t, models.EventInvoicePaid, actions.EventRefs{})
	}
	e.api.Get(e.base+"/events?category=payments").AssertOK().AssertJSONCount("data", 40).
		AssertJSONPath("last_page", float64(2)).
		AssertJSONPathWhere[string]("next_page_url", func(u string) bool { return strings.Contains(u, "category=payments") && strings.Contains(u, "page=2") })
	e.api.Get(e.base+"/events?category=payments&page=2").AssertOK().AssertJSONCount("data", 1)
}

func TestTheAPIListsResolvesAndReopensTodos(t *testing.T) {
	e := newEventsAPI(t)
	e.guest.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, e.web)
	soon := record(t, e.web, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	e.web.Command("todos:scan").AssertSuccessful()

	list := e.api.Get(e.base+"/todos").AssertOK().AssertJSONPath("total", float64(1)).
		AssertJSONPath("data.0.kind", "expense_due").AssertJSONPath("data.0.category", "reminders").
		AssertJSONPath("data.0.expense_number", *soon.Number).AssertJSONPath("data.0.amount", "1000.00").
		AssertJSONPath("data.0.resolved_at", nil)
	id := int64(list.JSON[struct {
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data[0].ID)
	e.api.Get(e.base+"/todos?category=unpaired_payments").AssertOK().AssertJSONCount("data", 0)
	e.api.Get(e.base+"/todos?since=2026-12-04T00:00:00Z").AssertOK().AssertJSONCount("data", 0)

	e.api.PostJSON(e.base+"/todos/"+itoa(id)+"/resolution", nil).AssertCreated().
		AssertJSONPath("id", float64(id)).AssertJSONPathWhere[string]("resolved_at", func(s string) bool { return s != "" })
	e.api.Get(e.base+"/todos").AssertOK().AssertJSONCount("data", 0)
	e.api.Get(e.base+"/todos?completion=completed").AssertOK().AssertJSONCount("data", 1)

	e.api.DeleteJSON(e.base + "/todos/" + itoa(id) + "/resolution").AssertNoContent()
	e.api.Get(e.base+"/todos").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.resolved_at", nil)

	e.api.PostJSON(e.base+"/resolved-todos", map[string]any{"category": "others"}).AssertNoContent()
	e.api.Get(e.base+"/todos").AssertOK().AssertJSONCount("data", 1)
	e.api.PostJSON(e.base+"/resolved-todos", map[string]any{"category": "reminders"}).AssertNoContent()
	e.api.Get(e.base+"/todos").AssertOK().AssertJSONCount("data", 0)

	e.api.PostJSON(e.base+"/resolved-todos", map[string]any{"category": "everything"}).
		AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("error.code", "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.category", func(m []any) bool { return len(m) == 1 })
}

func TestTheAPIManagesWebhooks(t *testing.T) {
	e := newEventsAPI(t)
	created := e.api.PostJSON(e.base+"/webhooks", map[string]any{
		"url": hookURL, "active": true, "auth_header": "Bearer s3cret", "events": []string{"invoice_created", "invoice_paid"},
	}).AssertCreated().AssertJSONPath("url", hookURL).AssertJSONPath("active", true).
		AssertJSONMissingPath("auth_header").AssertJSONPath("events", []any{"invoice_created", "invoice_paid"}).
		AssertJSONPath("deliveries", []any{}).AssertJSONPathWhere[string]("secret", func(s string) bool { return s != "" })
	id := idOfJSON(created)
	path := e.base + "/webhooks/" + itoa(id)

	e.api.Get(e.base+"/webhooks").AssertOK().AssertJSONPath("total", float64(1)).
		AssertJSONPath("data.0.id", float64(id)).AssertJSONPath("data.0.last_delivery_status", nil).AssertJSONMissingPath("data.0.secret").AssertJSONMissingPath("data.0.auth_header")
	e.api.Get(path).AssertOK().AssertJSONPath("url", hookURL).AssertJSONMissingPath("secret").AssertJSONMissingPath("auth_header")

	e.api.PatchJSON(path, map[string]any{"active": false}).AssertOK().
		AssertJSONPath("active", false).AssertJSONPath("url", hookURL).AssertJSONMissingPath("auth_header").AssertJSONMissingPath("secret").
		AssertJSONPath("events", []any{"invoice_created", "invoice_paid"})
	e.api.PatchJSON(path, map[string]any{"events": []string{"subject_created"}, "auth_header": nil}).AssertOK().
		AssertJSONPath("events", []any{"subject_created"}).AssertJSONMissingPath("auth_header").AssertJSONMissingPath("secret").AssertJSONPath("active", false)
	e.guest.AssertDatabaseHas("webhooks", db.Values{"id": id, "active": false, "auth_header": nil})

	e.api.DeleteJSON(path).AssertNoContent()
	e.api.Get(path).AssertNotFound().AssertJSONPath("error.code", "WEBHOOK_NOT_FOUND")
	e.guest.AssertDatabaseMissing("webhooks", db.Values{"id": id})
}

func idOfJSON(res *webtest.Response) int64 {
	return res.JSON[struct {
		ID int64 `json:"id"`
	}]().ID
}

func TestTheAPIValidatesWebhooksWithThePagesRules(t *testing.T) {
	e := newEventsAPI(t)
	e.api.PostJSON(e.base+"/webhooks", map[string]any{"url": "not a url", "events": []string{"invoice_created", "nonsense"}}).
		AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("error.code", "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.url", func(m []any) bool { return len(m) == 1 }).
		AssertJSONPathWhere[map[string]any]("errors", func(m map[string]any) bool { _, ok := m["events.1"]; return ok })
	id := idOfJSON(e.api.PostJSON(e.base+"/webhooks", map[string]any{"url": hookURL, "events": []string{"invoice_created"}}).AssertCreated())
	e.api.PatchJSON(e.base+"/webhooks/"+itoa(id), map[string]any{"url": ""}).
		AssertStatus(http.StatusUnprocessableEntity).AssertJSONPathWhere[[]any]("errors.url", func(m []any) bool { return len(m) == 1 })
	e.guest.AssertDatabaseHas("webhooks", db.Values{"id": id, "url": hookURL})
	e.guest.AssertDatabaseCount("webhooks", 1)
}

func TestTheAPIRetriesAWebhookDeliveryOnceItIsNoLongerBeingSent(t *testing.T) {
	e := newEventsAPI(t)
	queued := queuetest.New(e.guest)
	id := idOfJSON(e.api.PostJSON(e.base+"/webhooks", map[string]any{"url": hookURL, "active": true, "events": []string{"subject_created"}}).AssertCreated())
	asseco(t, e.web)
	delivery := deliveriesOf(t, e.guest, id)[0]
	retry := e.base + "/webhooks/" + itoa(id) + "/deliveries/" + itoa(delivery.ID) + "/retry"

	e.api.Get(e.base+"/webhooks/"+itoa(id)).AssertOK().AssertJSONCount("deliveries", 1).
		AssertJSONPath("deliveries.0.idempotency_key", delivery.IdempotencyKey.String()).
		AssertJSONPath("deliveries.0.event", "subject_created").AssertJSONPath("deliveries.0.status", "pending")
	e.api.PostJSON(retry, nil).AssertStatus(http.StatusConflict).AssertJSONPath("error.code", "WEBHOOK_DELIVERY_PENDING")

	if _, err := db.Table("webhook_deliveries").WhereEq("id", delivery.ID).Update(e.guest.Context(), db.Values{"status": models.DeliveryFailed, "attempts": 6}); err != nil {
		t.Fatal(err)
	}
	e.api.PostJSON(retry, nil).AssertCreated().AssertJSONPath("id", float64(delivery.ID)).
		AssertJSONPath("status", "pending").AssertJSONPath("attempts", float64(0))
	queued.AssertPushed(func(job queuetest.Job[listeners.DeliverWebhook]) bool { return job.Job.DeliveryID == delivery.ID })
	other := idOfJSON(e.api.PostJSON(e.base+"/webhooks", map[string]any{"url": hookURL, "active": true, "events": []string{"invoice_paid"}}).AssertCreated())
	e.api.PostJSON(e.base+"/webhooks/"+itoa(other)+"/deliveries/"+itoa(delivery.ID)+"/retry", nil).
		AssertNotFound().AssertJSONPath("error.code", "WEBHOOK_DELIVERY_NOT_FOUND")
}

func TestWebhooksThroughTheAPIAreTheOwnersAlone(t *testing.T) {
	e := newEventsAPI(t)
	writer := e.guest.Create(factories.User)
	e.guest.Create(factories.Invitation.For(&e.account).State(factories.Member(writer, models.RoleWrite)))
	token := issueAPIToken(t, e.guest.ActingAs(&writer), "Člen")
	member := e.guest.WithToken(token)
	hook := idOfJSON(e.api.PostJSON(e.base+"/webhooks", map[string]any{"url": hookURL, "active": true, "events": []string{"invoice_created"}}).AssertCreated())

	member.Get(e.base+"/webhooks").AssertForbidden().AssertJSONPath("error.code", "FORBIDDEN")
	member.PostJSON(e.base+"/webhooks", map[string]any{"url": hookURL}).AssertForbidden()
	member.PatchJSON(e.base+"/webhooks/"+itoa(hook), map[string]any{"active": false}).AssertForbidden()
	member.DeleteJSON(e.base + "/webhooks/" + itoa(hook)).AssertForbidden()
	member.Get(e.base + "/events").AssertOK()
	member.Get(e.base + "/todos").AssertOK()
	e.guest.AssertDatabaseCount("webhooks", 1)
	e.guest.AssertDatabaseHas("webhooks", db.Values{"id": hook, "active": true})
}

func TestTheAPIKeepsEventsTodosAndWebhooksWithinTheirAccount(t *testing.T) {
	e := newEventsAPI(t)
	e.guest.TravelTo(day(t, "2026-12-03"))
	foreign, account := strangerWithAccount(e.guest)
	supplier := asseco(t, foreign)
	record(t, foreign, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	foreignHook := addWebhook(t, foreign, webhookForm(nil))
	foreign.Command("todos:scan").AssertSuccessful()
	todos := todosOf(foreign, "")
	if len(todos) != 1 {
		t.Fatalf("foreign todos = %+v", todos)
	}

	e.api.Get(e.base+"/events").AssertOK().AssertJSONCount("data", 0)
	e.api.Get(e.base+"/todos").AssertOK().AssertJSONCount("data", 0)
	e.api.Get(e.base+"/webhooks").AssertOK().AssertJSONCount("data", 0)
	e.api.PostJSON(e.base+"/todos/"+itoa(todos[0].ID)+"/resolution", nil).AssertNotFound().AssertJSONPath("error.code", "TODO_NOT_FOUND")
	e.api.DeleteJSON(e.base+"/todos/"+itoa(todos[0].ID)+"/resolution").AssertNotFound().AssertJSONPath("error.code", "TODO_NOT_FOUND")
	e.api.PostJSON(e.base+"/resolved-todos", map[string]any{}).AssertNoContent()
	hook := e.base + "/webhooks/" + itoa(foreignHook.ID)
	e.api.Get(hook).AssertNotFound().AssertJSONPath("error.code", "WEBHOOK_NOT_FOUND")
	e.api.PatchJSON(hook, map[string]any{"active": false, "url": "https://evil.example.com"}).AssertNotFound()
	e.api.DeleteJSON(hook).AssertNotFound()
	e.api.Get("/api/accounts/"+itoa(account.ID)+"/events").AssertNotFound().AssertJSONPath("error.code", "ACCOUNT_NOT_FOUND")

	e.guest.AssertDatabaseHas("webhooks", db.Values{"id": foreignHook.ID, "url": hookURL, "active": true})
	e.guest.AssertDatabaseHas("todos", db.Values{"id": todos[0].ID, "resolved_at": nil})
	if got := len(loggedEvents(foreign, "")); got == 0 {
		t.Fatal("the foreign account lost its events")
	}
}

func TestWebhookCredentialsAreWriteOnlyAndSignDeliveriesAfterAnEdit(t *testing.T) {
	e := newEventsAPI(t)
	queuetest.New(e.guest)
	receiver := httpclienttest.New(e.guest).Respond("hooks.example.com/*", httpclienttest.Status(http.StatusNoContent)).PreventStrayRequests()
	created := e.api.PostJSON(e.base+"/webhooks", webhookForm(map[string]any{"events": []string{"subject_created"}})).AssertCreated()
	id := idOfJSON(created)
	secret := created.JSON[struct {
		Secret string `json:"secret"`
	}]().Secret
	path := e.base + "/webhooks/" + itoa(id)
	e.api.PatchJSON(path, map[string]any{"active": true}).AssertOK().AssertJSONMissingPath("auth_header").AssertJSONMissingPath("secret")
	asseco(t, e.web)
	delivery := deliveriesOf(t, e.guest, id)[0]
	e.guest.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertSucceeded()
	receiver.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("Authorization", "Bearer s3cret") && req.HasHeader("X-Webhook-Signature", webhooks.Sign(secret, req.Body))
	})
}

func TestRevokingAnIntegrationRemovesOnlyItsWebhooksAndPendingDeliveries(t *testing.T) {
	o := newAPIOwner(t)
	queuetest.New(o.guest)
	receiver := httpclienttest.New(o.guest).PreventStrayRequests()
	first := issueAPIToken(t, o.web, "Integration")
	second := issueAPIToken(t, o.web, "Integration")
	a := o.guest.WithToken(first)
	b := o.guest.WithToken(second)
	path := accountPath(o.account, "/webhooks")
	form := webhookForm(map[string]any{"events": []string{"subject_created"}})
	web := addWebhook(t, o.web, form)
	owned := idOfJSON(a.PostJSON(path, form).AssertCreated())
	other := idOfJSON(b.PostJSON(path, form).AssertCreated())
	item := path + "/" + itoa(owned)
	a.Get(path).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", float64(owned))
	b.Get(path).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", float64(other))
	a.Get(path + "/" + itoa(web.ID)).AssertNotFound()
	a.Get(item).AssertOK()
	another := memberOf(o.guest, o.user, models.RoleOwner, "Other company")
	a.Get(accountPath(another, "/webhooks/"+itoa(owned))).AssertNotFound()
	asseco(t, o.web)
	delivery := deliveriesOf(t, o.guest, owned)[0]
	b.Get(item).AssertNotFound()
	b.PatchJSON(item, map[string]any{"active": false}).AssertNotFound()
	b.PostJSON(item+"/deliveries/"+itoa(delivery.ID)+"/retry", nil).AssertNotFound()
	b.DeleteJSON(item).AssertNotFound()
	o.guest.AssertDatabaseHas("webhooks", db.Values{"id": owned, "active": true})
	id := o.web.Get("/settings/user/api-credentials").Prop[int64]("tokens.0.id")
	submit(t, o.web, http.MethodDelete, "/settings/user/api-credentials/"+itoa(id), nil).AssertRedirect("/settings/user/api-credentials")
	a.Get(path).AssertUnauthorized()
	o.guest.AssertDatabaseMissing("webhooks", db.Values{"id": owned})
	o.guest.AssertDatabaseMissing("webhook_deliveries", db.Values{"webhook_id": owned})
	o.guest.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertSucceeded()
	receiver.AssertSentCount(0)
	b.Get(path + "/" + itoa(other)).AssertOK()
	if err := actions.LogEvent(o.guest.Context(), o.account.ID, models.EventContactCreated, actions.EventRefs{}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{web.ID, other} {
		if got := len(deliveriesOf(t, o.guest, id)); got != 2 {
			t.Fatalf("webhook %d got %d deliveries", id, got)
		}
	}
}

func TestPaymentReversalsReachTheFeedAndOnlyTheirOwnWebhook(t *testing.T) {
	e := newEventsAPI(t)
	queuetest.New(e.guest)
	hook := addWebhook(t, e.web, webhookForm(map[string]any{"events": []string{"invoice_payment_removed", "expense_payment_removed", "invoice_uncollectible_removed", "invoice_updated"}}))
	buyer := asseco(t, e.web)
	inv := issue(t, e.web, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-01-01", "lines": []any{line("Service", "1", "100", "0")}}))
	onInvoice(t, e.web, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-01-02", "amount": "100"})
	reportPage(e.web, "?year=2026&basis=paid").AssertProp("report.totals.income", "100.00")
	onInvoice(t, e.web, http.MethodDelete, inv.ID, "/paid", nil)
	reportPage(e.web, "?year=2026&basis=paid").AssertProp("report.totals.income", "0.00")
	onInvoice(t, e.web, http.MethodPost, inv.ID, "/uncollectible", nil)
	onInvoice(t, e.web, http.MethodDelete, inv.ID, "/uncollectible", nil)
	expense := record(t, e.web, expenseForm(buyer.ID, nil))
	onExpense(t, e.web, http.MethodPost, expense.ID, "/paid", nil, "EXPENSE_PAID")
	onExpense(t, e.web, http.MethodDelete, expense.ID, "/paid", nil, "EXPENSE_UNPAID")
	account := newBankAccount(e.web, "CZK")
	imported(t, e.web, account.ID, "vypis.gpc", gpc(gpcLine{amount: 5, vs: "99999", name: "Other"}), nil)
	want := []string{"bank_statement_imported", "expense_unpaid", "expense_paid", "invoice_payment_removed", "invoice_paid"}
	assertNames(t, apiEventNames(e.api.Get(e.base+"/events?category=payments").AssertOK()), want...)
	assertEvents(t, loggedEvents(e.web, "?category=payments"), want...)
	deliveries := deliveriesOf(t, e.guest, hook.ID)
	if len(deliveries) != 3 || deliveries[0].Event != models.WebhookInvoicePaymentRemoved || deliveries[1].Event != models.WebhookInvoiceUncollectibleRemoved || deliveries[2].Event != models.WebhookExpensePaymentRemoved {
		t.Fatalf("unexpected reversal deliveries %v", deliveries)
	}
}

func TestAnExpiredTokenStopsPendingAndNewWebhookDeliveries(t *testing.T) {
	o := newAPIOwner(t)
	queuetest.New(o.guest)
	receiver := httpclienttest.New(o.guest).PreventStrayRequests()
	token := issueAPIToken(t, o.web, "Shop", models.APIWebhooks)
	path := accountPath(o.account, "/webhooks")
	form := webhookForm(map[string]any{"events": []string{"subject_created"}})
	hook := idOfJSON(o.guest.WithToken(token).PostJSON(path, form).AssertCreated())
	asseco(t, o.web)
	delivery := deliveriesOf(t, o.guest, hook)[0]

	o.guest.Travel(90 * 24 * time.Hour)
	o.guest.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertSucceeded()
	receiver.AssertSentCount(0)
	o.guest.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": models.DeliveryFailed})

	if err := actions.LogEvent(o.guest.Context(), o.account.ID, models.EventContactCreated, actions.EventRefs{}); err != nil {
		t.Fatal(err)
	}
	o.guest.AssertDatabaseCount("webhook_deliveries", 1)
	o.guest.AssertDatabaseHas("webhooks", db.Values{"id": hook})
}
