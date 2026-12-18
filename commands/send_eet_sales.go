package commands

import (
	"context"
	"errors"

	"go.laravel.com/console"

	"app/actions"
)

type SendEetSales struct{}

func (*SendEetSales) Name() string { return "eet:send-sales" }
func (*SendEetSales) Description() string {
	return "Send the EET sales not recorded yet, renew certificates before they expire and drop sales left unsent a month after EET was switched off (the hourly job)"
}

func (c *SendEetSales) Run(ctx context.Context, out *console.Console) error {
	renewed, renewalErr := actions.RenewEetCertificates(ctx)
	n, err := actions.SendDueEetSales(ctx)
	dropped, purgeErr := actions.PurgeAbandonedEetSales(ctx)
	if err := errors.Join(renewalErr, err, purgeErr); err != nil {
		return err
	}
	out.Successf("Renewed %d EET certificates, sent %d EET sales, dropped %d left unsent.", renewed, n, dropped)
	return nil
}
