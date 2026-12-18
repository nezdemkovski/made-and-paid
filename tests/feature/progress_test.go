package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/queuetest"

	"app/jobs"
	"app/tests"
)

func TestBackgroundProgressReportsAStallAndRecovers(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 15, 12, 1, 0, 0, time.UTC)
	client.TravelTo(start)
	check := func(status int, state string) {
		t.Helper()
		client.Get("/api/health/progress").AssertStatus(status).AssertJSONPath("status", state)
	}
	check(http.StatusServiceUnavailable, "scheduler_stalled")
	queued := queuetest.New(client)
	client.Command("schedule:run").AssertSuccessful()
	queued.AssertPushed[jobs.RecordWorkerProgress]()
	check(http.StatusServiceUnavailable, "worker_stalled")
	client.Attempt(jobs.RecordWorkerProgress{}).AssertSucceeded()
	check(http.StatusOK, "ok")
	client.TravelTo(start.Add(3 * time.Minute))
	check(http.StatusServiceUnavailable, "scheduler_stalled")
	client.Command("schedule:run").AssertSuccessful()
	check(http.StatusServiceUnavailable, "worker_stalled")
	client.Attempt(jobs.RecordWorkerProgress{}).AssertSucceeded()
	check(http.StatusOK, "ok")
}
