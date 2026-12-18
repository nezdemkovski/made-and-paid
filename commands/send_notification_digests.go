package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

type SendNotificationDigests struct {
	runDay
}

func (*SendNotificationDigests) Name() string { return "notifications:send-digests" }
func (*SendNotificationDigests) Description() string {
	return "Email the morning summaries of yesterday's notifications (the hourly job)"
}

func (c *SendNotificationDigests) Run(ctx context.Context, out *console.Console) error {
	n, err := actions.SendNotificationDigests(ctx, c.day())
	if err != nil {
		return err
	}
	out.Successf("Sent %d summaries.", n)
	return nil
}
