package migrations

import (
	"context"
	"go.laravel.com/db"
)

func reportStartYear(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table report_settings add column business_start_year smallint check (business_start_year between 1800 and 2100)")
	return err
}
