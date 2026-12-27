package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func directAPITokens(ctx context.Context) error {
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
	if err := schema.Alter(ctx, "personal_access_tokens", func(table *schema.Blueprint) {
		table.DropForeign("personal_access_tokens_name_foreign")
		table.DropIndex("personal_access_tokens_name_index")
	}); err != nil {
		return err
	}
	if _, err := db.Table("personal_access_tokens").Delete(ctx); err != nil {
		return err
	}
	return schema.Drop(ctx, "api_credentials")
}
