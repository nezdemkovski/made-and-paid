package migrations

import (
	"context"

	"go.laravel.com/db"
)

func classifyEUPurchases(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table expenses add column eu_purchase text not null default ''")
	return err
}
