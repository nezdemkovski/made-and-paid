package migrations

import (
	"context"

	"go.laravel.com/db"
)

func classifyRecurringEUPurchases(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table expense_generators add column eu_purchase text not null default ''")
	return err
}
