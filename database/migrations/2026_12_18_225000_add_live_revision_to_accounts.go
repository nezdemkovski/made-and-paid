package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addLiveRevisionToAccounts(ctx context.Context) error {
	return schema.Alter(ctx, "accounts", func(table *schema.Blueprint) {
		table.BigInteger("live_revision").Default(0)
	})
}
