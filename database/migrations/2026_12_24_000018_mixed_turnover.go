package migrations

import (
	"context"

	"go.laravel.com/db"
)

func mixedTurnover(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table invoices add column vat_turnover_amount numeric(20,2)")
	return err
}
