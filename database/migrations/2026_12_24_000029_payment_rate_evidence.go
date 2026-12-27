package migrations

import (
	"context"

	"go.laravel.com/db"
)

func paymentRateEvidence(ctx context.Context) error {
	_, err := db.Exec(ctx, `
 alter table invoice_payments add column rate_provider text, add column rate_published_on date, add column units_per_euro numeric;
 alter table expense_payments add column rate_provider text, add column rate_published_on date, add column units_per_euro numeric;
 `)
	return err
}
