package migrations

import (
	"context"

	"go.laravel.com/db"
)

func recordCarCommissioning(ctx context.Context) error {
	_, err := db.Exec(ctx, `alter table expenses add column vat_car_used_on date check (vat_car_used_on is null or (vat_car_limit and vat_car_used_on between date '2024-01-01' and date '2026-12-31' and vat_car_used_on >= coalesce(taxable_fulfillment_due, issued_on)))`)
	return err
}
