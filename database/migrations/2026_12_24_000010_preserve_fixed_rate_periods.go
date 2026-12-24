package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func preserveFixedRatePeriods(ctx context.Context) error {
	return schema.Alter(ctx, "exchange_rates", func(table *schema.Blueprint) {
		table.DropUnique("exchange_rates_account_id_currency_unique")
		table.Index("account_id", "currency", "valid_from", "valid_until")
	})
}
