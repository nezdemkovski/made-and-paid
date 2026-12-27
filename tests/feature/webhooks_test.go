package feature_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/validation"

	"app/actions"
	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/support/apierr"
	"app/support/webhooks"
	"app/tests"
)

type webhookView struct {
	ID                 int64    `json:"id"`
	URL                string   `json:"url"`
	Active             bool     `json:"active"`
	AuthHeader         *string  `json:"auth_header"`
	Events             []string `json:"events"`
	LastDeliveryStatus *string  `json:"last_delivery_status"`
}

const hookURL = "https://hooks.example.com/fakturace"

func webhookForm(overrides map[string]any) map[string]any {
	form := map[string]any{"url": hookURL, "active": true, "auth_header": "Bearer s3cret", "events": []string{"invoice_created", "invoice_paid"}}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func addWebhook(t *testing.T, client *laraveltest.Client, form map[string]any) webhookView {
	t.Helper()
	return submit(t, client.From("/settings/webhooks/create"), http.MethodPost, "/settings/webhooks", form).
		AssertRedirectContains("/settings/webhooks/").AssertInertia("Webhooks/Show").AssertFlash("toast.code", "WEBHOOK_CREATED").
		Prop[webhookView]("webhook")
}

func webhooksOf(client *laraveltest.Client) []webhookView {
	return client.Get("/settings/webhooks").AssertOK().AssertInertia("Webhooks/Index").Prop[[]webhookView]("webhooks")
}

func deliveriesOf(t *testing.T, client *laraveltest.Client, webhookID int64) []models.WebhookDelivery {
	t.Helper()
	deliveries, err := model.Query[models.WebhookDelivery]().WhereEq("webhook_id", webhookID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return deliveries
}

func TestTheOwnerManagesWebhooks(t *testing.T) {
	client, _ := ownerClient(t)
	client.Get("/settings/webhooks/create").AssertOK().AssertInertia("Webhooks/Create").
		AssertProp("eventGroups.0.group", "invoice").AssertProp("eventGroups.0.events.0", "invoice_created")

	hook := addWebhook(t, client, webhookForm(map[string]any{"auth_header": "  Bearer s3cret  ", "events": []string{"invoice_paid", "invoice_paid", "subject_created"}}))
	if hook.URL != hookURL || !hook.Active || *hook.AuthHeader != "Bearer s3cret" || len(hook.Events) != 2 {
		t.Fatalf("stored %+v", hook)
	}
	for _, path := range []string{"/settings/webhooks", "/settings/webhooks/create", "/settings/webhooks/" + itoa(hook.ID)} {
		client.Get(path).AssertOK().AssertProp("webhooks.0.id", hook.ID).AssertProp("webhooks.0.url", hookURL).
			AssertPropMissing("webhooks.0.auth_header").AssertPropMissing("webhooks.0.secret")
	}
	if secret := client.Get("/settings/webhooks/" + itoa(hook.ID)).AssertOK().Prop[string]("secret"); len(secret) < 20 {
		t.Fatalf("secret %q", secret)
	}
	if list := webhooksOf(client); len(list) != 1 || list[0].LastDeliveryStatus != nil {
		t.Fatalf("list %+v", list)
	}

	submit(t, client, http.MethodPut, "/settings/webhooks/"+itoa(hook.ID), webhookForm(map[string]any{"active": false, "auth_header": "", "events": []string{"expense_created"}})).
		AssertRedirect("/settings/webhooks/"+itoa(hook.ID)).AssertFlash("toast.code", "WEBHOOK_SAVED")
	client.Get("/settings/webhooks/"+itoa(hook.ID)).AssertOK().AssertProp("webhook.auth_header", nil)
	if got := webhooksOf(client)[0]; got.Active || len(got.Events) != 1 || got.Events[0] != "expense_created" {
		t.Fatalf("updated %+v", got)
	}

	submit(t, client, http.MethodDelete, "/settings/webhooks/"+itoa(hook.ID), nil).AssertRedirect("/settings/webhooks").AssertFlash("toast.code", "WEBHOOK_DELETED")
	if list := webhooksOf(client); len(list) != 0 {
		t.Fatalf("left %+v", list)
	}
}

func TestWebhookCreationWithARevokedTokenReturnsNoWebhook(t *testing.T) {
	o := newAPIOwner(t)
	issueAPIToken(t, o.web, "Shop", models.APIWebhooks)
	const settings = "/settings/user/api-credentials"
	id := o.web.Get(settings).Prop[int64]("tokens.0.id")
	submit(t, o.web, http.MethodDelete, settings+"/"+itoa(id), nil).AssertRedirect(settings)

	hook, err := actions.CreateWebhook(o.guest.Context(), o.account.ID, &id, actions.WebhookForm{
		URL: hookURL, Active: true, Events: []models.WebhookEvent{models.WebhookInvoiceCreated},
	})
	if !apierr.IsForeignKeyViolation(err) {
		t.Fatalf("expected the revoked token to prevent webhook creation, got %v", err)
	}
	if hook.ID != 0 || hook.Secret.Value != "" {
		t.Fatal("failed webhook creation returned a record or signing secret")
	}
	o.guest.AssertDatabaseMissing("webhooks", db.Values{"account_id": o.account.ID, "url": hookURL})
}

func TestWebhookListsShowTheLatestDeliveryAndSkipHistoryOnEmptyPages(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, &queries)
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	web := client.ActingAs(&user)
	api := client.WithToken(issueAPIToken(t, web, "Skript"))
	path := accountPath(account, "/webhooks")
	for range 40 {
		api.PostJSON(path, webhookForm(nil)).AssertCreated()
	}
	empty := api.PostJSON(path, webhookForm(nil)).AssertCreated().JSON[webhookView]()
	hook := api.PostJSON(path, webhookForm(map[string]any{"active": false})).AssertCreated().JSON[webhookView]()
	_, other := strangerWithAccount(client.NewBrowser())
	delivery := func(owner int64, status models.WebhookDeliveryStatus, created string) {
		t.Helper()
		if err := db.Table("webhook_deliveries").Insert(client.Context(), db.Values{
			"account_id": owner, "webhook_id": hook.ID, "event": models.WebhookInvoiceCreated,
			"payload": "{}", "status": status, "created_at": day(t, created),
		}); err != nil {
			t.Fatal(err)
		}
	}
	delivery(account.ID, models.DeliveryFailed, "2026-12-03")
	delivery(account.ID, models.DeliveryDelivered, "2026-12-02")
	delivery(other.ID, models.DeliveryFailed, "2026-12-04")

	web.Get("/settings/webhooks").AssertOK().AssertProp("webhooks.40.id", empty.ID).AssertProp("webhooks.40.last_delivery_status", nil).
		AssertProp("webhooks.41.id", hook.ID).AssertProp("webhooks.41.last_delivery_status", "delivered")
	api.Get(path+"?page=2").AssertOK().AssertJSONCount("data", 2).AssertJSONPath("data.0.last_delivery_status", nil).
		AssertJSONPath("data.1.id", float64(hook.ID)).AssertJSONPath("data.1.active", false).
		AssertJSONPath("data.1.last_delivery_status", "delivered").AssertJSONMissingPath("data.1.auth_header").
		AssertJSONMissingPath("data.1.secret")
	before := queries.CountFrom("webhook_deliveries")
	api.Get(path+"?page=3").AssertOK().AssertJSONCount("data", 0).AssertJSONPath("total", float64(42))
	if queries.CountFrom("webhook_deliveries") != before {
		t.Error("empty webhook page read delivery history")
	}
}

func TestAWebhookPatchKeepsTheAuthorizationChangedBeforeTheWriteLock(t *testing.T) {
	var id int64
	var latest string
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(ctx context.Context, query db.ExecutedQuery) {
			if id == 0 {
				return
			}
			sql := strings.ReplaceAll(strings.ToLower(query.SQL), `"`, "")
			if strings.HasPrefix(sql, "update webhooks ") || strings.Contains(sql, "from webhooks ") && strings.Contains(sql, "for update") {
				id = 0
				return
			}
			if strings.Contains(sql, "from webhooks ") {
				latest += "x"
				target := id
				id = 0
				if _, err := db.Table("webhooks").WhereEq("id", target).Update(ctx, db.Values{"auth_header": latest}); err != nil {
					t.Fatal(err)
				}
				id = target
			}
		}
	}))
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	api := client.WithToken(issueAPIToken(t, client.ActingAs(&user), "Skript"))
	path := accountPath(account, "/webhooks")
	hook := api.PostJSON(path, webhookForm(nil)).AssertCreated().JSON[webhookView]()
	id = hook.ID
	api.PatchJSON(path+"/"+itoa(hook.ID), map[string]any{"active": false}).AssertOK().AssertJSONPath("active", false)
	if latest == "" {
		t.Fatal("no edit before the webhook was written")
	}
	client.AssertDatabaseHas("webhooks", db.Values{"id": hook.ID, "auth_header": latest, "active": false})
}

func TestAWebhookNeedsAnHttpURLAndKnownEvents(t *testing.T) {
	client, _ := ownerClient(t)
	for field, form := range map[string]map[string]any{
		"url":      webhookForm(map[string]any{"url": "ftp://example.com/x"}),
		"events.0": webhookForm(map[string]any{"events": []string{"unknown"}}),
	} {
		submit(t, client.From("/settings/webhooks/create").WithoutRedirects(), http.MethodPost, "/settings/webhooks", form).AssertRedirectBackWithErrors(field)
	}
	client.AssertDatabaseCount("webhooks", 0)
}

func TestOnlyTheOwnerSeesWebhooks(t *testing.T) {
	client, account := ownerClient(t)
	hook := addWebhook(t, client, webhookForm(nil))
	for _, role := range []models.Role{models.RoleWrite, models.RoleAccountant} {
		member := joined(client, account, role)
		assertErrorPage(member.Get("/settings/webhooks"), http.StatusForbidden)
		assertErrorPage(submit(t, member, http.MethodDelete, "/settings/webhooks/"+itoa(hook.ID), nil), http.StatusForbidden)
	}
	client.AssertDatabaseHas("webhooks", db.Values{"id": hook.ID})
}

func TestAnotherAccountsWebhookIsNotFound(t *testing.T) {
	client, _ := ownerClient(t)
	hook, delivery, queued := queuedDelivery(t, client)
	other := stranger(client)

	path := "/settings/webhooks/" + itoa(hook.ID)
	assertErrorPage(other.Get(path), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodPut, path, webhookForm(map[string]any{"url": "https://other.example.com"})), http.StatusNotFound)
	assertErrorPage(submit(t, other, http.MethodDelete, path, nil), http.StatusNotFound)
	if list := webhooksOf(other); len(list) != 0 {
		t.Fatalf("stranger sees %+v", list)
	}
	client.AssertDatabaseHas("webhooks", db.Values{"id": hook.ID, "url": hookURL})
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "pending", "attempts": 0})
	queued.AssertPushedTimes[listeners.DeliverWebhook](1)
}

func TestAnEventQueuesADeliveryToEveryActiveWebhookSubscribedToIt(t *testing.T) {
	client, _ := ownerClient(t)
	queued := queuetest.New(client)
	subscribed := addWebhook(t, client, webhookForm(nil))
	other := addWebhook(t, client, webhookForm(map[string]any{"events": []string{"expense_created"}}))
	inactive := addWebhook(t, client, webhookForm(map[string]any{"active": false}))
	buyer := asseco(t, client)

	inv := issue(t, client, invoiceForm(buyer.ID, nil))

	deliveries := deliveriesOf(t, client, subscribed.ID)
	if len(deliveries) != 1 || deliveries[0].Event != models.WebhookInvoiceCreated || deliveries[0].Status != models.DeliveryPending {
		t.Fatalf("deliveries %+v", deliveries)
	}
	payload := deliveries[0].Payload.V
	body, _ := payload["body"].(map[string]any)
	if payload["event_name"] != "invoice_created" || payload["webhook_id"] != float64(subscribed.ID) || body["number"] != *inv.Number ||
		body["client_name"] != "Asseco Central Europe, a.s." || body["subject_id"] != float64(buyer.ID) || body["total"] != inv.Total ||
		!strings.HasSuffix(body["html_url"].(string), "/invoices/"+itoa(inv.ID)) || body["locked"] != false {
		t.Fatalf("payload %+v", payload)
	}
	if len(deliveriesOf(t, client, other.ID)) != 0 || len(deliveriesOf(t, client, inactive.ID)) != 0 {
		t.Fatal("a webhook not subscribed to invoice_created, or inactive, got a delivery")
	}
	queued.AssertPushed(func(job queuetest.Job[listeners.DeliverWebhook]) bool { return job.Job.DeliveryID == deliveries[0].ID })

	onInvoice(t, client, http.MethodPost, inv.ID, "/paid", nil)
	if got := deliveriesOf(t, client, subscribed.ID); len(got) != 2 || got[1].Event != models.WebhookInvoicePaid {
		t.Fatalf("after payment %+v", got)
	}
}

func TestARolledBackChangeSendsNoWebhook(t *testing.T) {
	client, account := ownerClient(t)
	queued := queuetest.New(client)
	hook := addWebhook(t, client, webhookForm(map[string]any{"events": []string{"subject_created"}}))
	buyer := asseco(t, client)
	queued.AssertPushed(func(queuetest.Job[listeners.DeliverWebhook]) bool { return true })
	before := len(deliveriesOf(t, client, hook.ID))

	rollback := errors.New("rolled back")
	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		if err := actions.LogEvent(ctx, account.ID, models.EventContactCreated, actions.EventRefs{ContactID: &buyer.ID}); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	if got := len(deliveriesOf(t, client, hook.ID)); got != before {
		t.Fatalf("%d deliveries after a rollback, %d before", got, before)
	}
	if pushed := len(queued.Pushed[listeners.DeliverWebhook]()); pushed != before {
		t.Fatalf("%d jobs pushed for %d deliveries", pushed, before)
	}
}

func TestStoreContactRollsBackWhenWebhookDeliveryCannotBeRecorded(t *testing.T) {
	client, account := ownerClient(t, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database", "DB_QUEUE_CONNECTION": "", "DB_QUEUE_TABLE": "jobs"}))
	hook := addWebhook(t, client, webhookForm(map[string]any{"events": []string{"subject_created"}}))
	ctx := client.Context()
	if _, err := db.Exec(ctx, "alter table webhook_deliveries add constraint reject_contact_delivery check (false)"); err != nil {
		t.Fatal(err)
	}

	form := actions.ContactForm{
		Name:    validation.Sometimes[string]{Value: "Transaction test", Present: true},
		Country: validation.Sometimes[string]{Value: "CZ", Present: true},
	}
	failed, err := actions.StoreContact(ctx, account.ID, form)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != "reject_contact_delivery" {
		t.Fatalf("StoreContact error = %v, want reject_contact_delivery", err)
	}
	if failed.ID != 0 {
		t.Fatalf("returned rolled-back contact ID %d", failed.ID)
	}
	client.AssertDatabaseEmpty("contacts")
	client.AssertDatabaseMissing("events", db.Values{"name": models.EventContactCreated})
	client.AssertDatabaseEmpty("webhook_deliveries")
	assertDeliveryJobs(t, client, false, false)

	if _, err := db.Exec(ctx, "alter table webhook_deliveries drop constraint reject_contact_delivery"); err != nil {
		t.Fatal(err)
	}
	created, err := actions.StoreContact(ctx, account.ID, form)
	if err != nil || created.ID == 0 {
		t.Fatalf("StoreContact returned ID %d and error %v", created.ID, err)
	}
	client.AssertDatabaseHas("contacts", db.Values{"id": created.ID, "account_id": account.ID})
	client.AssertDatabaseHas("events", db.Values{"name": models.EventContactCreated, "contact_id": created.ID, "account_id": account.ID})
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"webhook_id": hook.ID})
	assertDeliveryJobs(t, client, true, false)
}

func queuedDelivery(t *testing.T, client *laraveltest.Client) (webhookView, models.WebhookDelivery, *queuetest.Fake) {
	t.Helper()
	queued := queuetest.New(client)
	hook := addWebhook(t, client, webhookForm(map[string]any{"events": []string{"subject_created"}}))
	asseco(t, client)
	return hook, deliveriesOf(t, client, hook.ID)[0], queued
}

func TestADeliveryPostsTheSignedPayloadWithTheAuthHeader(t *testing.T) {
	client, _ := ownerClient(t)
	receiver := httpclienttest.New(client).Respond("hooks.example.com/*", httpclienttest.Status(http.StatusNoContent)).PreventStrayRequests()
	hook, delivery, _ := queuedDelivery(t, client)
	secret := client.Get("/settings/webhooks/" + itoa(hook.ID)).Prop[string]("secret")

	client.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertSucceeded()

	receiver.AssertSent(func(req *httpclienttest.Request) bool {
		data := req.Data()
		return req.Method == http.MethodPost && req.URL == hookURL && req.HasHeader("Authorization", "Bearer s3cret") &&
			req.HasHeader("User-Agent", "Fakturace-Webhooks/1.0") && req.HasHeader("Content-Type", "application/json") &&
			req.HasHeader("X-Webhook-Signature", webhooks.Sign(secret, req.Body)) && data["event_name"] == "subject_created"
	})
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "delivered", "attempts": 1, "response_status": 204, "error": nil, "next_attempt_at": nil})
	client.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertSucceeded()
	receiver.AssertSentCount(1)
	if got := webhooksOf(client)[0].LastDeliveryStatus; got == nil || *got != "delivered" {
		t.Fatalf("last delivery status %v", got)
	}
}

func TestAFailedDeliveryIsRetriedWithBackoffAndFailsAfterSixAttempts(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	httpclienttest.New(client).Respond("hooks.example.com/*", httpclienttest.Status(http.StatusInternalServerError)).PreventStrayRequests()
	_, delivery, _ := queuedDelivery(t, client)

	for attempt, wait := range webhooks.Backoff {
		client.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertFailed()
		client.AssertDatabaseHas("webhook_deliveries", db.Values{
			"id": delivery.ID, "status": "pending", "attempts": attempt + 1, "response_status": 500, "error": "HTTP 500",
			"next_attempt_at": day(t, "2026-12-03").Add(wait),
		})
	}
	client.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertSucceeded()
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "failed", "attempts": 6, "next_attempt_at": nil})
	if o := (listeners.DeliverWebhook{}).JobOptions(); o.Tries != 6 || !slices.Equal(o.Backoff, webhooks.Backoff) {
		t.Errorf("job options %+v", o)
	}
}

func TestWebhookRecoveryKeepsTheOriginalPayloadAndClearsPreviousFailures(t *testing.T) {
	client, _ := ownerClient(t)
	now := day(t, "2026-12-03")
	client.TravelTo(now)
	receiver := httpclienttest.New(client).Respond("hooks.example.com/*", httpclienttest.NewSequence(
		httpclienttest.Status(http.StatusTooManyRequests),
		httpclienttest.FailedConnection(),
		httpclienttest.Status(http.StatusNoContent),
	)).PreventStrayRequests()
	_, delivery, queued := queuedDelivery(t, client)
	job := queued.Pushed[listeners.DeliverWebhook]()[0].Job

	client.Attempt(job).AssertFailed()
	now = now.Add(webhooks.Backoff[0])
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "pending", "attempts": 1, "response_status": 429, "next_attempt_at": now})

	client.TravelTo(now)
	client.Attempt(job, queuetest.Number(2)).AssertFailed()
	got, err := model.Find[models.WebhookDelivery](client.Context(), delivery.ID)
	if err != nil || got.ResponseStatus != nil || got.Error == nil || *got.Error == "" || *got.Error == "HTTP 429" {
		t.Fatalf("delivery %+v, %v", got, err)
	}

	client.TravelTo(now.Add(webhooks.Backoff[1]))
	client.Attempt(job, queuetest.Number(3)).AssertSucceeded()
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "delivered", "attempts": 3, "response_status": http.StatusNoContent, "error": nil, "next_attempt_at": nil})
	receiver.AssertSentCount(3)
	sent := receiver.Sent()
	for i, req := range sent {
		if !req.HasHeader("Idempotency-Key", delivery.IdempotencyKey.String()) || !bytes.Equal(req.Body, sent[0].Body) {
			t.Fatalf("request %d lost the delivery identity or payload", i+1)
		}
	}
}

func TestTheOwnerRetriesADeliveryFromItsWebhooksPage(t *testing.T) {
	client, _ := ownerClient(t)
	var answers []httpclienttest.Answer
	for range webhooks.MaxAttempts {
		answers = append(answers, httpclienttest.Status(http.StatusBadGateway))
	}
	answers = append(answers, httpclienttest.Status(http.StatusNoContent))
	receiver := httpclienttest.New(client).Respond("hooks.example.com/*", httpclienttest.NewSequence(answers...)).PreventStrayRequests()
	hook, delivery, queued := queuedDelivery(t, client)
	for range webhooks.Backoff {
		client.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertFailed()
	}
	client.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertSucceeded()

	client.Get("/settings/webhooks/"+itoa(hook.ID)).AssertOK().AssertInertia("Webhooks/Show").
		AssertProp("deliveries.0.id", delivery.ID).AssertProp("deliveries.0.status", "failed").AssertProp("deliveries.0.error", "HTTP 502")

	retry := "/settings/webhooks/" + itoa(hook.ID) + "/deliveries/" + itoa(delivery.ID) + "/retry"
	assertErrorPage(submit(t, stranger(client.NewBrowser()), http.MethodPost, retry, nil), http.StatusNotFound)
	other := addWebhook(t, client, webhookForm(nil))
	assertErrorPage(submit(t, client, http.MethodPost, "/settings/webhooks/"+itoa(other.ID)+"/deliveries/"+itoa(delivery.ID)+"/retry", nil), http.StatusNotFound)
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "failed", "response_status": http.StatusBadGateway})
	queued.AssertPushedTimes[listeners.DeliverWebhook](1)

	submit(t, client, http.MethodPost, retry, nil).
		AssertRedirect("/settings/webhooks/"+itoa(hook.ID)).AssertFlash("toast.code", "WEBHOOK_DELIVERY_RETRIED")
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "pending", "attempts": 0, "error": nil})
	queued.AssertPushedTimes[listeners.DeliverWebhook](2)

	client.Attempt(queued.Pushed[listeners.DeliverWebhook]()[1].Job).AssertSucceeded()
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "delivered", "attempts": 1, "response_status": 204, "error": nil, "next_attempt_at": nil})
	receiver.AssertSentCount(7)
	sent := receiver.Sent()
	key := delivery.IdempotencyKey.String()
	for _, req := range sent {
		if !req.HasHeader("Idempotency-Key", key) || !bytes.Equal(req.Body, sent[0].Body) {
			t.Fatal("delivery identity or payload changed on retry")
		}
	}
	client.Get("/settings/webhooks/"+itoa(hook.ID)).AssertProp("deliveries.0.idempotency_key", key)
}

func TestARefusedRetryLeavesTheDeliveryReadyToRetry(t *testing.T) {
	var refused int64
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners, laravel.ListenAtDispatch(func(_ context.Context, e events.WebhookDeliveryQueued) error {
			if e.DeliveryID == refused {
				return apierr.Conflict("RETRY_REFUSED", "Retry refused")
			}
			return nil
		}))
	}))
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	web := client.ActingAs(&user)
	httpclienttest.New(web).Respond("hooks.example.com/*", httpclienttest.Status(http.StatusNoContent)).PreventStrayRequests()
	hook, delivery, queued := queuedDelivery(t, web)
	web.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertSucceeded()
	page := "/settings/webhooks/" + itoa(hook.ID)
	retry := page + "/deliveries/" + itoa(delivery.ID) + "/retry"
	refused = delivery.ID
	assertFlashedError(submit(t, web.From(page), http.MethodPost, retry, nil).AssertRedirect(page), "RETRY_REFUSED")
	web.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "delivered", "attempts": 1})
	queued.AssertPushedTimes[listeners.DeliverWebhook](1)
	refused = 0
	submit(t, web, http.MethodPost, retry, nil).AssertFlash("toast.code", "WEBHOOK_DELIVERY_RETRIED")
	queued.AssertPushedTimes[listeners.DeliverWebhook](2)
}

func TestADeliveryStillBeingSentIsNotRetried(t *testing.T) {
	client, _ := ownerClient(t)
	receiver := httpclienttest.New(client).Respond("hooks.example.com/*", httpclienttest.NewSequence(
		httpclienttest.Status(http.StatusBadGateway), httpclienttest.Status(http.StatusNoContent),
	)).PreventStrayRequests()
	hook, delivery, queued := queuedDelivery(t, client)
	client.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertFailed()
	page := "/settings/webhooks/" + itoa(hook.ID)

	res := submit(t, client.From(page), http.MethodPost, page+"/deliveries/"+itoa(delivery.ID)+"/retry", nil).AssertRedirect(page)
	assertFlashedError(res, "WEBHOOK_DELIVERY_PENDING")
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "pending", "attempts": 1})
	queued.AssertPushedTimes[listeners.DeliverWebhook](1)

	client.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertSucceeded()
	client.Attempt(listeners.DeliverWebhook{DeliveryID: delivery.ID}).AssertSucceeded()
	receiver.AssertSentCount(2)
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "delivered", "attempts": 2})
}

func TestContactWebhooksKeepTheLastSnapshotAfterDeletion(t *testing.T) {
	client, _ := ownerClient(t)
	queuetest.New(client)
	hook := addWebhook(t, client, webhookForm(map[string]any{"events": []string{"subject_created", "subject_updated", "subject_removed"}}))
	buyer := asseco(t, client)
	path := "/contacts/" + itoa(buyer.ID)
	submit(t, client, http.MethodPut, path, map[string]any{"name": "Renamed", "type": "both"}).AssertRedirect(path)
	client.Delete(path).AssertRedirect("/contacts")
	client.AssertDatabaseHas("events", db.Values{"name": models.EventContactUpdated})
	client.AssertDatabaseHas("events", db.Values{"name": models.EventContactDeleted, "detail": "Renamed"})
	deliveries := deliveriesOf(t, client, hook.ID)
	assertWebhookSequence(t, deliveries, models.WebhookSubjectCreated, models.WebhookSubjectUpdated, models.WebhookSubjectRemoved)
	for i, d := range deliveries {
		body := d.Payload.V["body"].(map[string]any)
		if body["id"] != float64(buyer.ID) || (body["name"] == "Renamed") != (i > 0) {
			t.Fatalf("snapshot %d: %+v", i, body)
		}
	}
}

func assertWebhookSequence(t *testing.T, deliveries []models.WebhookDelivery, expected ...models.WebhookEvent) {
	t.Helper()
	if len(deliveries) != len(expected) {
		t.Fatalf("got %d deliveries, want %v", len(deliveries), expected)
	}
	for i, d := range deliveries {
		if d.Event != expected[i] || d.Payload.V["event_name"] != string(expected[i]) {
			t.Fatalf("delivery %d: %+v, want %s", i, d, expected[i])
		}
	}
}

func TestInboxWebhooksDistinguishAttachmentDeletionAndEmptying(t *testing.T) {
	client, _ := inboxOwner(t)
	queuetest.New(client)
	hook := addWebhook(t, client, webhookForm(map[string]any{"events": []string{"inbox_file_created", "inbox_file_updated", "inbox_file_removed", "inbox_file_removed_all"}}))
	e := record(t, client, expenseForm(asseco(t, client).ID, nil))
	f := uploaded(t, client, "invoice.pdf", pdf)
	path := "/inbox/files/" + itoa(f.ID)
	onInbox(t, client, http.MethodPatch, path, map[string]any{"note": "Paid"}, "INBOX_NOTE_SAVED")
	submit(t, client, http.MethodPost, path+"/attachment", map[string]any{"expense_id": e.ID}).AssertRedirect("/expenses/" + itoa(e.ID))
	removed := uploaded(t, client, "delete.pdf", pdf)
	onInbox(t, client, http.MethodDelete, "/inbox/files/"+itoa(removed.ID), nil, "INBOX_FILE_DELETED")
	uploaded(t, client, "a.pdf", pdf)
	uploaded(t, client, "b.pdf", pdf)
	onInbox(t, client, http.MethodDelete, "/inbox", nil, "INBOX_EMPTIED")
	ds := deliveriesOf(t, client, hook.ID)
	assertWebhookSequence(t, ds, models.WebhookInboxFileCreated, models.WebhookInboxFileUpdated, models.WebhookInboxFileRemoved,
		models.WebhookInboxFileCreated, models.WebhookInboxFileRemoved, models.WebhookInboxFileCreated, models.WebhookInboxFileCreated, models.WebhookInboxFileRemovedAll)
	body := func(index int) map[string]any { return ds[index].Payload.V["body"].(map[string]any) }
	if body(0)["path"] != nil || body(0)["note"] != nil || body(1)["note"] != "Paid" || body(2)["id"] != float64(f.ID) || body(2)["expense"].(map[string]any)["id"] != float64(e.ID) || body(4)["expense"] != nil || body(7)["count"] != float64(2) {
		t.Fatalf("inbox snapshots: %+v", ds)
	}
}

func TestGeneratorWebhooksDistinguishTemplatesSchedulesAndInvoices(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	queuetest.New(client)
	hook := addWebhook(t, client, webhookForm(map[string]any{"events": models.WebhookEvents}))
	buyer := asseco(t, client)
	for _, recurring := range []bool{false, true} {
		form := generatorForm(buyer.ID, map[string]any{"recurring": recurring, "start_on": "2026-12-04"})
		g := saveGenerator(t, client, form)
		path := "/generators/" + itoa(g.ID)
		form["name"] = "Updated"
		submit(t, client, http.MethodPut, path, form).AssertRedirect(path)
		if recurring {
			onGenerator(t, client, http.MethodPost, g.ID, "/pause", "GENERATOR_PAUSED")
			onGenerator(t, client, http.MethodDelete, g.ID, "/pause", "GENERATOR_RESUMED")
			client.TravelTo(day(t, "2026-12-04"))
			client.Command("invoices:issue-recurring").AssertSuccessful()
		}
		submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/generators")
	}
	ds := deliveriesOf(t, client, hook.ID)
	assertWebhookSequence(t, ds,
		models.WebhookSubjectCreated, models.WebhookGeneratorCreated, models.WebhookGeneratorUpdated,
		models.WebhookGeneratorRemoved, models.WebhookRecurringGeneratorCreated, models.WebhookRecurringGeneratorUpdated,
		models.WebhookRecurringGeneratorPaused, models.WebhookRecurringGeneratorCreated, models.WebhookInvoiceCreated,
		models.WebhookRecurringGeneratorInvoiceCreated, models.WebhookRecurringGeneratorRemoved)
	body := func(i int) map[string]any { return ds[i].Payload.V["body"].(map[string]any) }
	if body(2)["name"] != "Updated" || body(6)["active"] != false || body(7)["active"] != true || body(9)["invoice"].(map[string]any)["id"] != body(8)["id"] {
		t.Fatal("incorrect generator snapshot")
	}
}

func TestInventoryWebhooksIncludeStockAfterEachMove(t *testing.T) {
	client, _ := ownerClient(t)
	queuetest.New(client)
	hook := addWebhook(t, client, webhookForm(map[string]any{"events": models.WebhookEvents}))
	item := addStock(t, client, "HOOK", map[string]any{"quantity": "0", "private_note": "internal"})
	path := "/inventory-items/" + itoa(item.ID)
	submit(t, client, http.MethodPatch, path, map[string]any{"name": "Changed"}).AssertProp("item.name", "Changed")
	form := map[string]any{"direction": "in", "quantity": "2", "price": "10", "moved_on": "2026-11-05", "private_note": "internal"}
	move := lastMove(movedStock(t, client, item.ID, form))
	movePath := "/inventory-moves/" + itoa(move.ID)
	form["quantity"] = "3"
	submit(t, client, http.MethodPut, movePath, form).AssertInertia("Inventory/Show")
	submit(t, client.From(path), http.MethodPost, path+"/archive", nil).AssertProp("item.archived", true)
	submit(t, client.From(path), http.MethodDelete, path+"/archive", nil).AssertProp("item.archived", false)
	submit(t, client, http.MethodDelete, movePath, nil).AssertInertia("Inventory/Show")
	submit(t, client, http.MethodDelete, path, nil).AssertInertia("Inventory/Index")
	ds := deliveriesOf(t, client, hook.ID)
	assertWebhookSequence(t, ds,
		models.WebhookInventoryItemCreated, models.WebhookInventoryItemUpdated, models.WebhookInventoryMoveCreated,
		models.WebhookInventoryMoveUpdated, models.WebhookInventoryItemArchived, models.WebhookInventoryItemUnarchived,
		models.WebhookInventoryMoveRemoved, models.WebhookInventoryItemRemoved)
	for i, want := range map[int]string{2: "2.000", 3: "3.000", 6: "0"} {
		body := ds[i].Payload.V["body"].(map[string]any)
		stock := body["inventory_item"].(map[string]any)
		if body["id"] != float64(move.ID) || stock["quantity"] != want || stock["id"] != float64(item.ID) || body["private_note"] != nil || stock["private_note"] != nil {
			t.Fatalf("move %d: %+v", i, body)
		}
	}
}

func TestStockWebhooksFollowImportsInvoicesAndBulkCleanup(t *testing.T) {
	client, _ := ownerClient(t)
	queuetest.New(client)
	hook := addWebhook(t, client, webhookForm(map[string]any{"events": []string{"inventory_item_created", "inventory_item_updated", "inventory_item_removed", "inventory_item_archived", "inventory_move_created", "inventory_move_updated", "inventory_move_removed"}}))
	item := addStock(t, client, "SKU-7", nil)
	importCsv(client, "/inventory-imports/create", "/inventory-imports", "comma", "name,sku,quantity,native_retail_price,supply_type\n,SKU-7,5,,\nNew,NEW-1,3,99,service\nOther,,,450,\n").AssertRedirect("/inventory-items")
	buyer := asseco(t, client)
	l := line("Product", "1", "250", "0")
	l["inventory_item_id"] = item.ID
	form := invoiceForm(buyer.ID, map[string]any{"lines": []any{l}})
	inv := stockInvoice(t, client, form)
	path := "/invoices/" + itoa(inv.ID)
	l["quantity"] = "2"
	submit(t, client, http.MethodPut, path, form).AssertValid()
	submit(t, client, http.MethodDelete, path, nil).AssertValid()
	submit(t, client, http.MethodDelete, "/price-list", nil).AssertValid()
	submit(t, client, http.MethodDelete, "/inventory", nil).AssertValid()
	ds := deliveriesOf(t, client, hook.ID)
	assertWebhookSequence(t, ds,
		models.WebhookInventoryItemCreated, models.WebhookInventoryMoveCreated, models.WebhookInventoryItemUpdated,
		models.WebhookInventoryMoveCreated, models.WebhookInventoryItemCreated, models.WebhookInventoryMoveCreated,
		models.WebhookInventoryItemCreated, models.WebhookInventoryMoveCreated, models.WebhookInventoryMoveUpdated,
		models.WebhookInventoryMoveRemoved, models.WebhookInventoryItemRemoved, models.WebhookInventoryItemArchived,
		models.WebhookInventoryItemArchived)
}

func TestOverdueWebhooksCatchUpOncePerSubscription(t *testing.T) {
	client, _ := ownerClient(t)
	queuetest.New(client)
	client.TravelTo(day(t, "2026-12-03"))
	form := webhookForm(map[string]any{"events": []string{"invoice_overdue", "expense_overdue"}})
	hook := addWebhook(t, client, form)
	expensesOnly := addWebhook(t, client, webhookForm(map[string]any{"events": []string{"expense_overdue"}}))
	buyer := asseco(t, client)
	dates := map[string]any{"issued_on": "2026-12-01", "due_on": "2026-12-03"}
	inv := issue(t, client, invoiceForm(buyer.ID, dates))
	expense := record(t, client, expenseForm(buyer.ID, dates))
	issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "due_on": "2026-12-02"}))
	client.Command("todos:scan").AssertSuccessful()
	assertWebhookSequence(t, deliveriesOf(t, client, hook.ID))
	client.TravelTo(day(t, "2026-12-05"))
	late := addWebhook(t, client, form)
	client.Command("todos:scan").AssertSuccessful()
	client.Command("todos:scan").AssertSuccessful()
	ds := deliveriesOf(t, client, hook.ID)
	assertWebhookSequence(t, ds, models.WebhookInvoiceOverdue, models.WebhookExpenseOverdue)
	assertWebhookSequence(t, deliveriesOf(t, client, expensesOnly.ID), models.WebhookExpenseOverdue)
	assertWebhookSequence(t, deliveriesOf(t, client, late.ID))
	if ds[0].Payload.V["body"].(map[string]any)["id"] != float64(inv.ID) || ds[1].Payload.V["body"].(map[string]any)["id"] != float64(expense.ID) {
		t.Fatal("overdue notification for the wrong document")
	}
}

func TestPaymentWebhooksKeepAddedAndRemovedPayments(t *testing.T) {
	client, _ := ownerClient(t)
	queuetest.New(client)
	hook := addWebhook(t, client, webhookForm(map[string]any{"events": []string{"invoice_payment_added", "invoice_paid", "invoice_payment_removed", "expense_payment_added", "expense_paid", "expense_payment_removed"}}))
	buyer := asseco(t, client)
	form := map[string]any{"lines": []any{line("Work", "1", "100", "0")}}
	inv := issue(t, client, invoiceForm(buyer.ID, form))
	expense := record(t, client, expenseForm(buyer.ID, form))
	for _, amount := range []string{"40", "60"} {
		payment := map[string]any{"paid_on": "2026-11-05", "amount": amount}
		onInvoice(t, client, http.MethodPost, inv.ID, "/payments", payment)
		onExpense(t, client, http.MethodPost, expense.ID, "/payments", payment, "PAYMENT_RECORDED")
	}
	onInvoice(t, client, http.MethodDelete, inv.ID, "/paid", nil)
	onExpense(t, client, http.MethodDelete, expense.ID, "/paid", nil, "EXPENSE_UNPAID")
	ds := deliveriesOf(t, client, hook.ID)
	assertWebhookSequence(t, ds,
		models.WebhookInvoicePaymentAdded, models.WebhookExpensePaymentAdded, models.WebhookInvoicePaid,
		models.WebhookExpensePaid, models.WebhookInvoicePaymentRemoved, models.WebhookExpensePaymentRemoved)
	body := func(i int) map[string]any { return ds[i].Payload.V["body"].(map[string]any) }
	for i := range 2 {
		removed, ok := body(i + 4)["payments"].([]any)
		if !ok || len(removed) != 2 {
			t.Fatalf("missing reversed payments: %+v", body(i+4))
		}
		for j, want := range []string{"40.00", "60.00"} {
			added := body(i + 2*j)["payment"].(map[string]any)
			if added["amount"] != want || added["paid_on"] != "2026-11-05" || added["id"] != removed[j].(map[string]any)["id"] {
				t.Fatalf("payment %v, removed %v", added, removed)
			}
		}
	}
}

func subscribeForTest(t *testing.T, client *laraveltest.Client, events []models.WebhookEvent) webhookView {
	t.Helper()
	queuetest.New(client)
	return addWebhook(t, client, webhookForm(map[string]any{"events": events}))
}

func TestTagAndAttachmentChangesReachDocumentWebhooks(t *testing.T) {
	client, _ := inboxOwner(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	expense := record(t, client, expenseForm(buyer.ID, nil))
	hook := subscribeForTest(t, client, models.WebhookEvents)
	tags := map[string]any{"tags": []string{"Project"}}
	onInvoice(t, client, http.MethodPut, inv.ID, "/tags", tags)
	onExpense(t, client, http.MethodPut, expense.ID, "/tags", tags, "TAGS_SAVED")
	path := "/invoices/" + itoa(inv.ID)
	attach(client, path+"/attachments", "a.pdf", pdf).AssertRedirect(path)
	file := attachmentsOf(client, path, "invoice")[0]
	submit(t, client, http.MethodDelete, path+"/attachments/"+itoa(file.ID), nil).AssertRedirect(path)
	assertWebhookSequence(t, deliveriesOf(t, client, hook.ID), models.WebhookInvoiceUpdated, models.WebhookExpenseUpdated, models.WebhookInvoiceUpdated)
}

func TestWebhookHistoryExpiresCompletedDeliveriesAfterSixtyDays(t *testing.T) {
	e := newEventsAPI(t)
	ctx := e.guest.Context()
	id := idOfJSON(e.api.PostJSON(e.base+"/webhooks", map[string]any{"url": hookURL, "active": true, "events": []string{"subject_created"}}).AssertCreated())
	now := e.guest.Freeze().Now()
	insert := func(days int, status models.WebhookDeliveryStatus) int64 {
		t.Helper()
		n, err := db.Table("webhook_deliveries").InsertGetID(ctx, db.Values{"account_id": e.account.ID, "webhook_id": id, "event": models.WebhookSubjectCreated, "status": status, "created_at": now.Add(-time.Duration(days) * 24 * time.Hour), "payload": "{}"})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	old := insert(61, models.DeliveryFailed)
	boundary := insert(60, models.DeliveryFailed)
	delivered := insert(61, models.DeliveryDelivered)
	waiting := insert(61, models.DeliveryPending)
	for range 47 {
		insert(59, models.DeliveryFailed)
	}
	path := "/webhooks/" + itoa(id)
	e.api.Get(e.base+path).AssertOK().AssertJSONCount("deliveries", 50).AssertJSONPath("deliveries.49.id", float64(boundary))
	e.web.Get("/settings"+path).AssertOK().AssertProp("deliveries.49.id", boundary).AssertPropCount("deliveries", 50)
	e.guest.Attempt(jobs.PurgeWebhookDeliveries{}).AssertSucceeded()
	e.guest.Attempt(jobs.PurgeWebhookDeliveries{}).AssertSucceeded()
	e.guest.AssertDatabaseMissing("webhook_deliveries", db.Values{"id": old})
	e.guest.AssertDatabaseMissing("webhook_deliveries", db.Values{"id": boundary})
	e.guest.AssertDatabaseMissing("webhook_deliveries", db.Values{"id": delivered})
	e.guest.AssertDatabaseHas("webhook_deliveries", db.Values{"id": waiting})
	e.api.Get(e.base+path).AssertOK().AssertJSONCount("deliveries", 48)
	e.api.PostJSON(e.base+path+"/deliveries/"+itoa(old)+"/retry", nil).AssertNotFound()
}

func TestQueueExhaustionLeavesAPendingWebhookReadyForManualRetry(t *testing.T) {
	client, _ := ownerClient(t)
	httpclienttest.New(client).Respond("hooks.example.com/*", httpclienttest.NewSequence(
		httpclienttest.Status(http.StatusBadGateway), httpclienttest.Status(http.StatusNoContent),
	)).PreventStrayRequests()
	hook, delivery, queued := queuedDelivery(t, client)
	job := listeners.DeliverWebhook{DeliveryID: delivery.ID}
	failure := client.Attempt(job, queuetest.Number(webhooks.MaxAttempts)).AssertFailed().Err
	if err := job.Failed(client.Context(), failure); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("webhook_deliveries", db.Values{
		"id": delivery.ID, "status": "failed", "attempts": 1, "next_attempt_at": nil, "error": "HTTP 502",
	})
	page := "/settings/webhooks/" + itoa(hook.ID)
	submit(t, client.From(page), http.MethodPost, page+"/deliveries/"+itoa(delivery.ID)+"/retry", nil).AssertRedirect(page)
	queued.AssertPushedTimes[listeners.DeliverWebhook](2)
	client.Attempt(job).AssertSucceeded()
	if err := job.Failed(client.Context(), failure); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("webhook_deliveries", db.Values{"id": delivery.ID, "status": "delivered", "response_status": 204})
}
