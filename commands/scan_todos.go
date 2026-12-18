package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

type ScanTodos struct {
	runDay
}

func (*ScanTodos) Name() string { return "todos:scan" }
func (*ScanTodos) Description() string {
	return "Raise the date-driven reminders and resolve what is settled (the hourly job)"
}

func (c *ScanTodos) Run(ctx context.Context, out *console.Console) error {
	n, err := actions.ScanAllTodos(ctx, c.day())
	if err != nil {
		return err
	}
	out.Successf("Scanned %d accounts.", n)
	return nil
}
