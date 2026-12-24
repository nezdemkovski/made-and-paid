package migrations

import (
	"context"

	"go.laravel.com/db"
)

func recordVATAdjustmentNotification(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table invoices add column vat_adjustment_notified_on date")
	return err
}
