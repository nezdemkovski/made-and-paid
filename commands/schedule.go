package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
	"app/jobs"
	"app/jobs/cleanup"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("progress:scheduler", actions.RecordSchedulerProgress).EveryMinute().OnOneRunner()
	s.Job(jobs.RecordWorkerProgress{}).EveryMinute().OnOneRunner()
	s.Command("invoices:issue-recurring").Hourly().OnOneRunner().WithoutOverlapping()
	s.Command("expenses:create-recurring").Hourly().OnOneRunner().WithoutOverlapping()
	s.Job(cleanup.Sweep{}).EveryFiveMinutes().OnOneRunner()
	s.Job(jobs.PurgeOrphanFiles{}).Daily().OnOneRunner()
	s.Job(jobs.PurgeExpiredMCPAccess{}).EveryFiveMinutes().OnOneRunner()
	s.Command("auth:prune-tokens --hours=24").Daily().OnOneRunner()
	s.Job(jobs.PurgeExports{}).Daily().OnOneRunner()
	s.Job(jobs.PurgeWebhookDeliveries{}).Daily().OnOneRunner()
	s.Job(jobs.PurgeAutosavedDrafts{}).Daily().OnOneRunner()
	s.Job(jobs.PurgeTrash{}).Daily().OnOneRunner()
	s.Command("contacts:refresh-ares").DailyAt("01:30").Weekdays().OnOneRunner().WithoutOverlapping()
	s.Command("todos:scan").Hourly().OnOneRunner().WithoutOverlapping()
	s.Command("eet:send-sales").Hourly().OnOneRunner().WithoutOverlapping()
	s.Command("workflow:recover").EveryFiveMinutes().OnOneRunner().WithoutOverlapping()
	s.Command("workflow:prune").Daily().OnOneRunner()
	s.Command("emails:send-reminders").Hourly().OnOneRunner().WithoutOverlapping()
	s.Job(jobs.DeliverScheduledEmails{}).EveryFiveMinutes().OnOneRunner()
	s.Command("notifications:send-digests").Hourly().OnOneRunner().WithoutOverlapping()
	s.Command("notifications:send-monthly-summaries").Hourly().OnOneRunner().WithoutOverlapping()
}
