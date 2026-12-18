package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestRecurringIssuanceWaitsForItsJobs(t *testing.T) {
	for _, tc := range []struct {
		name    string
		webhook bool
		email   bool
	}{
		{"webhook", true, false},
		{"email", false, true},
		{"both", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database", "DB_QUEUE_CONNECTION": "", "DB_QUEUE_TABLE": "jobs"}))
			user := client.Create(factories.User)
			memberOf(client, user, models.RoleOwner, "Moje firma")
			client = client.ActingAs(&user)
			client.TravelTo(day(t, "2026-12-03"))
			buyer := emailedCustomer(t, client)
			g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04", "send_email": tc.email}))
			if tc.webhook {
				addWebhook(t, client, webhookForm(map[string]any{"events": []string{"invoice_created"}}))
			}
			client.TravelTo(day(t, "2026-12-04"))
			reject := "alter table jobs add constraint refuse_job check (payload not like '%DeliverWebhook%')"
			if tc.email {
				reject = "alter table jobs add constraint refuse_job check (payload not like '%EmailRecurringInvoice%')"
			}
			if _, err := db.Exec(client.Context(), reject); err != nil {
				t.Fatal(err)
			}
			client.Command("invoices:issue-recurring").AssertFailed()
			assertDeliveryJobs(t, client, false, false)
			client.AssertDatabaseCount("invoices", 0)
			client.AssertDatabaseCount("webhook_deliveries", 0)
			generatorPage(client, g.ID).AssertProp("generator.next_occurrence_on", "2026-12-04")

			if _, err := db.Exec(client.Context(), "alter table jobs drop constraint refuse_job"); err != nil {
				t.Fatal(err)
			}
			client.Command("invoices:issue-recurring").AssertSuccessful()
			client.Command("invoices:issue-recurring").AssertSuccessful()
			client.AssertDatabaseCount("invoices", 1)
			assertDeliveryJobs(t, client, tc.webhook, tc.email)
			generatorPage(client, g.ID).AssertProp("generator.next_occurrence_on", "2027-01-04")
		})
	}
}

func assertDeliveryJobs(t *testing.T, client *laraveltest.Client, webhook, email bool) {
	t.Helper()
	for job, queued := range map[string]bool{"DeliverWebhook": webhook, "EmailRecurringInvoice": email} {
		want := 0
		if queued {
			want = 1
		}
		n, err := db.Table("jobs").WhereLike("payload", "%"+job+"%", true).Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Errorf("%s jobs = %d, want %d", job, n, want)
		}
	}
}
