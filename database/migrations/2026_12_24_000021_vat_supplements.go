package migrations

import (
	"context"

	"go.laravel.com/db"
)

func vatSupplements(ctx context.Context) error {
	_, err := db.Exec(ctx, `create table vat_supplements (
 account_id bigint not null references accounts(id) on delete cascade,
 year integer not null,
 period text not null,
import_standard_base numeric(14,0) not null,
import_standard_tax numeric(14,0) not null,
import_reduced_base numeric(14,0) not null,
import_reduced_tax numeric(14,0) not null,
vehicle_base numeric(14,0) not null,
vehicle_tax numeric(14,0) not null,
additional_tax numeric(14,0) not null,
customs_base numeric(14,0) not null,
customs_claim numeric(14,0) not null,
standard_base numeric(14,0) not null,
standard_claim numeric(14,0) not null,
reduced_base numeric(14,0) not null,
reduced_claim numeric(14,0) not null,
correction numeric(14,0) not null,
asset_change numeric(14,0) not null,
 primary key(account_id,year,period)
 )`)
	return err
}
