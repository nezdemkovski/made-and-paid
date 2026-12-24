package migrations

import (
	"context"

	"go.laravel.com/db"
)

func stockValuation(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table inventory_items add column net_realizable_price numeric(20,5)"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "alter table inventory_moves add column acquisition_cost numeric(20,5) not null default 0")
	return err
}
