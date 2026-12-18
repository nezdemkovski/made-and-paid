package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

type IssueRecurringInvoices struct {
	runDay
}

func (*IssueRecurringInvoices) Name() string { return "invoices:issue-recurring" }
func (*IssueRecurringInvoices) Description() string {
	return "Issue the recurring invoices that are due now (the hourly job)"
}

func (c *IssueRecurringInvoices) Run(ctx context.Context, out *console.Console) error {
	n, err := actions.IssueDueInvoices(ctx, c.day())
	if err != nil {
		return err
	}
	out.Successf("Issued %d invoices.", n)
	return nil
}
