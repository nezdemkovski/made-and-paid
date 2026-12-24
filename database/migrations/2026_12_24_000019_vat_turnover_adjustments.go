package migrations

import (
	"context"

	"go.laravel.com/db"
)

func vatTurnoverAdjustments(ctx context.Context) error {
	_, err := db.Exec(ctx, `create table vat_turnover_adjustments (
 account_id bigint not null references accounts(id) on delete cascade,
 year integer not null check (year >= 2025),
 amount numeric(16,2) not null,
 note varchar(500) not null check (length(trim(note))>0),
 primary key(account_id,year)
 )`)
	return err
}
