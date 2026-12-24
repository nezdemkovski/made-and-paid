package migrations

import (
	"context"

	"go.laravel.com/db"
)

func classifyVATTurnover(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table invoices add column vat_turnover_class text")
	return err
}
