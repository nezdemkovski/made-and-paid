package migrations

import (
	"context"

	"go.laravel.com/db"
)

func vatTravellerRefunds(ctx context.Context) error {
	_, err := db.Exec(ctx, `create table vat_traveller_refunds (
 account_id bigint not null references accounts(id) on delete cascade,
 year integer not null,
 month smallint not null check (month between 1 and 12),
 amount numeric(16,2) not null check (amount >= 0),
 primary key(account_id,year,month)
 )`)
	return err
}
