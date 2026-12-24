package migrations

import (
	"context"
	"go.laravel.com/db"
)

func markUnspecifiedAdvances(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table invoice_payments add column unspecified_advance boolean not null default false")
	return err
}
