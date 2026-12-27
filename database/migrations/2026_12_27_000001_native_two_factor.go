package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func nativeTwoFactor(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("two_factor").Nullable()
		table.DropColumn("two_factor_secret", "two_factor_recovery_codes", "two_factor_confirmed_at")
	})
}
