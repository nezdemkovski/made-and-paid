package migrations

import (
	"context"

	"go.laravel.com/db"
)

func boundFixedExchangeRates(ctx context.Context) error {
	_, err := db.Exec(ctx, `alter table exchange_rates
		add column valid_from date,
		add column valid_until date,
		add constraint exchange_rates_valid_period check (
			(valid_from is null and valid_until is null) or
			(valid_from is not null and valid_until is not null and valid_from <= valid_until)
		)`)
	return err
}
