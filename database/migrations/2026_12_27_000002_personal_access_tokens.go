package migrations

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/schema"
)

func personalAccessTokens(ctx context.Context) error {
	if err := auth.CreateTokensTable(ctx); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "personal_access_tokens", func(table *schema.Blueprint) {
		table.Index("name")
		table.Foreign("name").References("api_credentials", "client_id").CascadeOnDelete()
	}); err != nil {
		return err
	}
	return schema.Drop(ctx, "api_tokens")
}
