package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/queue"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/tests"
)

func TestPendingRegistryRefreshesAreUniquePerContact(t *testing.T) {
	client, account := ownerClient(t)
	other, second := strangerWithAccount(client.NewBrowser())
	fields := map[string]any{"name": "Customer", "identities": ico("27082440")}
	first := addContact(t, client, fields)
	foreign := addContact(t, other, fields)
	queued := queuetest.New(client)
	client.Command("contacts:refresh-ares").AssertSuccessful()
	newcomer := addContact(t, client, map[string]any{"name": "New", "identities": ico("24680133")})
	client.Command("contacts:refresh-ares").AssertSuccessful()

	queued.AssertPushedTimes[jobs.RefreshAresContact](3)
	for id, company := range map[int64]int64{first.ID: account.ID, foreign.ID: second.ID, newcomer.ID: account.ID} {
		queued.AssertPushed(func(job queuetest.Job[jobs.RefreshAresContact]) bool {
			return job.Job.AccountID == company && job.Job.ContactID == id
		})
	}

	client.Travel(24 * time.Hour)
	client.Command("contacts:refresh-ares").AssertSuccessful()
	queued.AssertPushedTimes[jobs.RefreshAresContact](6)
}

func TestDelayedWorkersDoNotAccumulateEmailSweeps(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	dispatch := func() {
		t.Helper()
		if _, err := queue.Dispatch(client.Context(), jobs.DeliverScheduledEmails{}); err != nil {
			t.Fatal(err)
		}
	}
	dispatch()
	client.Travel(5 * time.Minute)
	dispatch()
	queued.AssertPushedTimes[jobs.DeliverScheduledEmails](1)

	client.Travel(15 * time.Minute)
	dispatch()
	queued.AssertPushedTimes[jobs.DeliverScheduledEmails](2)
}
