package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

type CreateRecurringExpenses struct {
	runDay
}

func (*CreateRecurringExpenses) Name() string { return "expenses:create-recurring" }
func (*CreateRecurringExpenses) Description() string {
	return "Create the recurring expenses that are due now (the hourly job)"
}

func (c *CreateRecurringExpenses) Run(ctx context.Context, out *console.Console) error {
	n, err := actions.CreateDueExpenses(ctx, c.day())
	if err != nil {
		return err
	}
	out.Successf("Created %d expenses.", n)
	return nil
}
