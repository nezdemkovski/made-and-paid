package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

type SendEmailReminders struct {
	runDay
}

func (*SendEmailReminders) Name() string { return "emails:send-reminders" }
func (*SendEmailReminders) Description() string {
	return "Send the due-date and overdue reminders that are due now (the hourly job)"
}

func (c *SendEmailReminders) Run(ctx context.Context, out *console.Console) error {
	n, err := actions.SendAllReminders(ctx, c.day())
	if err != nil {
		return err
	}
	out.Successf("Sent %d reminders.", n)
	return nil
}
