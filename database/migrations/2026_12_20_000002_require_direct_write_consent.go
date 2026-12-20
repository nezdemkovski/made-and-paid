package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func requireDirectWriteConsent(ctx context.Context) error {
	return schema.Alter(ctx, "mcp_grant_companies", func(table *schema.Blueprint) {
		table.Boolean("direct_writes").Default(false)
	})
}
