package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/actions"
	"app/listeners"
	"app/models"
)

func TestWebhookSubscriptionChangeBeforeRetry(t *testing.T) {
	for _, scenario := range []string{"paused", "deleted", "unchanged"} {
		t.Run(scenario, func(t *testing.T) {
			c, _ := ownerClient(t)
			h, d, _ := queuedDelivery(t, c)
			f := httpclienttest.New(c).Respond("hooks.example.com/*", httpclienttest.NewSequence(httpclienttest.Status(503), httpclienttest.Status(204))).PreventStrayRequests()
			job := listeners.DeliverWebhook{DeliveryID: d.ID}
			c.Attempt(job).AssertFailed()
			retryAt := deliveriesOf(t, c, h.ID)[0].NextAttemptAt
			if retryAt == nil {
				t.Fatal("missing retry")
			}
			page := "/settings/webhooks/" + itoa(h.ID)
			want := 1
			switch scenario {
			case "paused":
				submit(t, c, http.MethodPut, page, webhookForm(map[string]any{"active": false, "events": []string{"subject_created"}})).AssertFlash("toast.code", "WEBHOOK_SAVED")
				c.AssertDatabaseHas("webhooks", db.Values{"id": h.ID, "active": false})
			case "deleted":
				submit(t, c, http.MethodDelete, page, nil).AssertFlash("toast.code", "WEBHOOK_DELETED")
			default:
				want = 2
			}
			c.TravelTo(*retryAt)
			c.Attempt(job).AssertSucceeded()
			f.AssertSentCount(want)
			if scenario == "paused" {
				c.AssertDatabaseHas("webhook_deliveries", db.Values{"id": d.ID, "status": models.DeliveryFailed, "next_attempt_at": nil})
				if err := actions.RetryWebhookDelivery(c.Context(), d.AccountID, h.ID, d.ID); !hasErrorCode(err, "WEBHOOK_PAUSED") {
					t.Fatalf("paused retry: %v", err)
				}
				submit(t, c, http.MethodPut, page, webhookForm(map[string]any{"active": true, "events": []string{"subject_created"}})).AssertFlash("toast.code", "WEBHOOK_SAVED")
				if err := actions.RetryWebhookDelivery(c.Context(), d.AccountID, h.ID, d.ID); err != nil {
					t.Fatal(err)
				}
				c.Attempt(job).AssertSucceeded()
				f.AssertSentCount(2)
			}
		})
	}
}
