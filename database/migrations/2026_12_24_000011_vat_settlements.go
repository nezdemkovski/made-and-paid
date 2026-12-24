package migrations

import (
	"context"

	"go.laravel.com/db"
)

func vatSettlements(ctx context.Context) error {
	_, err := db.Exec(ctx, `create table vat_settlements (
 account_id bigint not null references accounts(id) on delete cascade,
 year integer not null,
 period text not null check(period in ('12m','4q')),
 coefficient smallint not null check(coefficient between 0 and 100),
 previous_base numeric(14,0) not null,
 previous_claim numeric(14,0) not null,
 adjustment numeric(14,0) not null,
 primary key(account_id,year,period)
 )`)
	return err
}
