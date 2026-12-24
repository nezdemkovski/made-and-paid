package migrations

import (
	"context"

	"go.laravel.com/db"
)

func recordIncomeTaxCost(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table expenses add column income_tax_cost numeric(20,2)")
	return err
}
