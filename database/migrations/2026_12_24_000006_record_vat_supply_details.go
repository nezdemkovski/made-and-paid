package migrations

import (
	"context"

	"go.laravel.com/db"
)

func recordVATSupplyDetails(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table invoices add column vat_domestic_rc boolean not null default false, add column vat_supply_count integer"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "alter table expenses add column vat_special_service boolean not null default false")
	return err
}
