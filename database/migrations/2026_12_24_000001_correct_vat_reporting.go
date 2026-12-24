package migrations

import (
	"context"

	"go.laravel.com/db"
)

func correctVATReporting(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table report_settings alter column vat_turnover_hard_limit set default 2536500"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "alter table expenses add column vat_car_limit boolean not null default false")
	return err
}
