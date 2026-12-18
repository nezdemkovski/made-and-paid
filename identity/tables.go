package identity

import (
	"context"

	"go.laravel.com/schema"
)

func CreateTables(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("two_factor_secret").Nullable()
		table.Text("two_factor_recovery_codes").Nullable()
		table.Timestamp("two_factor_confirmed_at").Nullable()
	})
	if err != nil {
		return err
	}
	return schema.Create(ctx, "user_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.Text("detail").Nullable()
		table.Timestamp("created_at").Index()
	})
}
