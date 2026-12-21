package migrations

import (
	"context"

	"go.laravel.com/db"
)

func keepPaidPercentBelowFullWhileOwed(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE invoices
		DROP COLUMN paid_percent,
		ADD COLUMN paid_percent integer GENERATED ALWAYS AS (CASE
			WHEN total - advances_total <= 0 THEN 0
			WHEN round(GREATEST(0, total - advances_total - paid_amount), scale(total)) = 0 THEN 100
			WHEN paid_amount <= 0 THEN 0
			ELSE LEAST(99, GREATEST(1, floor(paid_amount * 100 / (total - advances_total))))::integer
		END) STORED`)
	return err
}
