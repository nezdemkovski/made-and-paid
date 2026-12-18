package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

type SendMonthlySummaries struct {
	runDay
}

func (*SendMonthlySummaries) Name() string { return "notifications:send-monthly-summaries" }
func (*SendMonthlySummaries) Description() string {
	return "Email last month's summary to every login that has not had it yet (the hourly job)"
}

func (c *SendMonthlySummaries) Run(ctx context.Context, out *console.Console) error {
	n, err := actions.SendMonthlySummaries(ctx, c.day())
	if err != nil {
		return err
	}
	out.Successf("Sent %d summaries.", n)
	return nil
}
