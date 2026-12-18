package feature_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/listeners"
	"app/mails"
	"app/models"
)

func TestOverlappingWebhookResults(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second int
	}{
		{"late_error", 503, 204}, {"late_success", 204, 503}, {"two_successes", 204, 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := ownerClient(t)
			h, d, _ := queuedDelivery(t, c)
			attempts := 0
			receiver := httpclienttest.New(c).Respond("hooks.example.com/*", httpclienttest.AnswerFunc(func(_ *httpclienttest.Request) httpclienttest.Answer {
				attempts++
				if attempts == 1 {
					c.Attempt(listeners.DeliverWebhook{DeliveryID: d.ID})
					return httpclienttest.Status(tc.first)
				}
				return httpclienttest.Status(tc.second)
			})).PreventStrayRequests()
			c.Attempt(listeners.DeliverWebhook{DeliveryID: d.ID})
			receiver.AssertSentCount(1)
			final := deliveriesOf(t, c, h.ID)[0]
			if final.DeliveredAt != nil && (final.Status != models.DeliveryDelivered || final.NextAttemptAt != nil || final.Error != nil) {
				t.Errorf("inconsistent receipt: status %s, retry scheduled %t, error present %t", final.Status, final.NextAttemptAt != nil, final.Error != nil)
			}
			if final.Attempts == 0 || final.Attempts != len(receiver.Sent()) {
				t.Errorf("%d persisted attempts for %d requests", final.Attempts, len(receiver.Sent()))
			}
		})
	}
}

func TestOverlappingReminderExhaustion(t *testing.T) {
	c, u := committedClient(t)
	a := memberOf(c, u, models.RoleOwner, "Reminders")
	removeCommittedRow(t, c, "accounts", a.ID)
	o := c.ActingAs(&u)
	emails := mailtest.New(c)
	hook := subscribeForTest(t, o, []models.WebhookEvent{models.WebhookInvoiceReminderSent})
	c.TravelTo(day(t, "2026-11-02"))
	saveEmailSettings(t, o, map[string]any{"overdue_reminders": "send", "overdue_reminder_days": 3, "repeated_reminders": true})
	inv := issue(t, o, invoiceForm(emailedCustomer(t, o).ID, map[string]any{"due": 7}))
	for _, d := range []string{"2026-11-12", "2026-11-19", "2026-11-26"} {
		remind(t, o, d)
	}
	emails.AssertSentTimes[mails.Document](3)
	c.TravelTo(day(t, "2026-12-03"))
	ctx := c.Context()
	today := models.Today(ctx)
	var first, second error
	contendForRow(t, c, "invoices", inv.ID, func() { _, first = actions.SendReminders(ctx, a.ID, today) }, func() { _, second = actions.SendReminders(ctx, a.ID, today) })
	if first != nil || second != nil {
		t.Fatalf("sweeps failed: %v, %v", first, second)
	}
	emails.AssertSentTimes[mails.Document](3)
	tasks, err := db.Table("todos").WhereEq("invoice_id", inv.ID).WhereEq("kind", models.TodoInvoiceOverdue).WhereNull("resolved_at").Count(ctx)
	if err != nil || tasks != 1 {
		t.Fatalf("active tasks %d, error %v", tasks, err)
	}
	if got := len(deliveriesOf(t, o, hook.ID)); got != 3 {
		t.Fatalf("reminder deliveries %d, want 3", got)
	}
	if n := countEvents(t, o, "invoice_reminders_exhausted"); n != 1 {
		t.Errorf("%d exhausted events, want one", n)
	}
}

func TestWebhookRetryAfterSuccess(t *testing.T) {
	c, _ := ownerClient(t)
	h, d, _ := queuedDelivery(t, c)
	receiver := httpclienttest.New(c).Respond("hooks.example.com/*", httpclienttest.NewSequence(httpclienttest.Status(204), httpclienttest.Status(503), httpclienttest.Status(204))).PreventStrayRequests()
	job := listeners.DeliverWebhook{DeliveryID: d.ID}
	c.Attempt(job).AssertSucceeded()
	c.AssertDatabaseHas("webhook_deliveries", db.Values{"id": d.ID, "status": "delivered", "response_status": 204})
	page := "/settings/webhooks/" + itoa(h.ID)
	submit(t, c, http.MethodPost, page+"/deliveries/"+itoa(d.ID)+"/retry", nil).AssertFlash("toast.code", "WEBHOOK_DELIVERY_RETRIED")
	pending := deliveriesOf(t, c, h.ID)[0]
	if pending.DeliveredAt != nil || pending.ResponseStatus != nil {
		t.Errorf("fresh pending retry still shows the previous delivery timestamp or HTTP status")
	}
	c.Attempt(job).AssertFailed()
	receiver.AssertSentCount(2)
	c.AssertDatabaseHas("webhook_deliveries", db.Values{"id": d.ID, "status": "pending", "attempts": 1, "response_status": 503, "delivered_at": nil})
	c.Attempt(job).AssertSucceeded()
	receiver.AssertSentCount(3)
	final := deliveriesOf(t, c, h.ID)[0]
	if final.DeliveredAt == nil || final.Error != nil || final.NextAttemptAt != nil || final.Status != models.DeliveryDelivered {
		t.Fatal("delivery did not settle cleanly after retry")
	}
}

func TestWebhookWorkersShareDeliveryLock(t *testing.T) {
	c, u := committedClient(t)
	a := memberOf(c, u, models.RoleOwner, "Delivery")
	removeCommittedRow(t, c, "accounts", a.ID)
	_, d, _ := queuedDelivery(t, c.ActingAs(&u))
	started, finish := make(chan struct{}, 1), make(chan struct{})
	receiver := httpclienttest.New(c).Respond("hooks.example.com/*", httpclienttest.AnswerFunc(func(_ *httpclienttest.Request) httpclienttest.Answer {
		select {
		case started <- struct{}{}:
		case <-finish:
		}
		<-finish
		return httpclienttest.Status(204)
	})).PreventStrayRequests()
	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()
	first := make(chan error, 1)
	go func() { first <- actions.DeliverWebhook(ctx, d.ID) }()
	select {
	case <-started:
	case err := <-first:
		t.Fatalf("first worker ended early: %v", err)
	case <-ctx.Done():
		close(finish)
		t.Fatal(ctx.Err())
	}
	second := make(chan error, 1)
	go func() { second <- actions.DeliverWebhook(ctx, d.ID) }()
	select {
	case err := <-second:
		close(finish)
		if err != nil {
			t.Error(err)
		}
	case <-ctx.Done():
		close(finish)
		t.Error(ctx.Err())
	}
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	receiver.AssertSentCount(1)
	c.AssertDatabaseHas("webhook_deliveries", db.Values{"id": d.ID, "attempts": 1, "status": "delivered"})
}

func TestWebhookWorkerRecoversAfterExpiredLock(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2026-12-01"))
	_, d, _ := queuedDelivery(t, c)
	receiver := httpclienttest.New(c).Respond("hooks.example.com/*", httpclienttest.Status(204)).PreventStrayRequests()
	lock := cache.Use("database").Lock("webhook-delivery:"+itoa(d.ID), 20*time.Second)
	if ok, err := lock.Acquire(c.Context()); err != nil || !ok {
		t.Fatalf("lock %v, error %v", ok, err)
	}
	job := listeners.DeliverWebhook{DeliveryID: d.ID}
	c.Attempt(job).AssertSucceeded()
	receiver.AssertSentCount(0)
	c.TravelTo(day(t, "2026-12-02"))
	c.Attempt(job).AssertSucceeded()
	receiver.AssertSentCount(1)
	c.AssertDatabaseHas("webhook_deliveries", db.Values{"id": d.ID, "attempts": 1, "status": "delivered"})
}

func TestLateWebhookFailureCannotOverwriteReplacementSuccess(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2026-12-01"))
	_, d, _ := queuedDelivery(t, c)
	job := listeners.DeliverWebhook{DeliveryID: d.ID}
	replaced := false
	receiver := httpclienttest.New(c).Respond("hooks.example.com/*", httpclienttest.AnswerFunc(func(_ *httpclienttest.Request) httpclienttest.Answer {
		if replaced {
			return httpclienttest.Status(204)
		}
		replaced = true
		c.TravelTo(day(t, "2026-12-02"))
		c.Attempt(job).AssertSucceeded()
		return httpclienttest.Status(503)
	})).PreventStrayRequests()
	c.Attempt(job).AssertFailed()
	receiver.AssertSentCount(2)
	c.AssertDatabaseHas("webhook_deliveries", db.Values{"id": d.ID, "status": "delivered", "response_status": 204, "attempts": 2, "error": nil, "next_attempt_at": nil})
}
