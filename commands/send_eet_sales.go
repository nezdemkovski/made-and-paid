package commands

import (
	"context"
	"errors"

	"go.laravel.com/console"

	"app/actions"
	"app/workflows"
)

type SendEetSales struct{}

func (*SendEetSales) Name() string { return "eet:send-sales" }
func (*SendEetSales) Description() string {
	return "Start due EET certificate renewals, send pending sales and drop sales left unsent a month after EET was switched off"
}

func (c *SendEetSales) Run(ctx context.Context, out *console.Console) error {
	started, renewalErr := workflows.StartDueEetRenewals(ctx)
	n, err := actions.SendDueEetSales(ctx)
	dropped, purgeErr := actions.PurgeAbandonedEetSales(ctx)
	if err := errors.Join(renewalErr, err, purgeErr); err != nil {
		return err
	}
	out.Successf("Started %d EET certificate renewals, sent %d EET sales, dropped %d left unsent.", started, n, dropped)
	return nil
}
