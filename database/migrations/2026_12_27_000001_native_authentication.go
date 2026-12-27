package migrations

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func nativeAuthentication(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("two_factor").Nullable()
		table.DropColumn("two_factor_secret", "two_factor_recovery_codes", "two_factor_confirmed_at")
	}); err != nil {
		return err
	}
	if err := auth.CreateTokensTable(ctx); err != nil {
		return err
	}
	if err := schema.Drop(ctx, "api_tokens"); err != nil {
		return err
	}

	hooks := db.Table("webhooks").WhereNotNull("api_credential_id")
	if _, err := db.Table("webhook_deliveries").WhereEq("status", "pending").
		WhereIn("webhook_id", hooks.Select("id")).
		Update(ctx, db.Values{"status": "failed", "next_attempt_at": nil}); err != nil {
		return err
	}
	if _, err := hooks.Update(ctx, db.Values{"active": false}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "webhooks", func(table *schema.Blueprint) {
		table.DropConstrainedForeignID("api_credential_id")
		table.ForeignID("personal_access_token_id").Nullable().Constrained().CascadeOnDelete()
		table.Index("personal_access_token_id", "account_id", "id")
	}); err != nil {
		return err
	}
	return schema.Drop(ctx, "api_credentials")
}
