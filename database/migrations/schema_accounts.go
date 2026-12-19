package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAccountsTables(ctx context.Context) error {
	err := schema.Create(ctx, "accounts", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Timestamps()
		table.Boolean("mcp_disabled").Default(false)
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.String("email")
		table.String("role")
		table.JSONB("sections")
		table.String("invite_token_hash").Nullable().Unique()
		table.Boolean("is_default").Default(false)
		table.Timestamp("invited_at")
		table.Timestamp("accepted_at").Nullable()
		table.Timestamps()

		table.Unique("account_id", "email")
		table.Unique("account_id", "user_id")
		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "user_preferences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("app_theme")
		table.String("language").Default("en")
		table.Boolean("monthly_summary").Default(true)
		table.Timestamps()
		table.String("last_monthly_summary").Nullable()
		table.String("interface_language").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "ownership_transfers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("from_user_id").Nullable().References("users").NullOnDelete()
		table.String("email")
		table.String("owner_token_hash").Unique()
		table.String("new_owner_token_hash").Unique()
		table.Timestamp("owner_confirmed_at").Nullable()
		table.Timestamp("new_owner_confirmed_at").Nullable()
		table.Timestamp("expires_at")
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Index("account_id")
	})
}

func createSettingsTables(ctx context.Context) error {
	err := schema.Create(ctx, "number_series", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("format")
		table.Boolean("is_default").Default(false)
		table.Timestamps()

		table.Index("account_id", "type")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "companies", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Unique().Constrained().CascadeOnDelete()
		table.String("full_name").Nullable()
		table.String("street").Nullable()
		table.String("city").Nullable()
		table.String("zip").Nullable()
		table.String("country")
		table.String("time_zone")
		table.JSONB("identities").Default(db.Raw("'[]'::jsonb"))
		table.String("vat_no").Nullable()
		table.String("vat_mode")
		table.Text("registration_note").Nullable()
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.String("web").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "document_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Unique().Constrained().CascadeOnDelete()
		table.Integer("due")
		table.String("payment_method")
		table.String("custom_payment_method").Nullable()
		table.String("unit_name").Nullable()
		table.String("registry_updates").Default("on")
		table.String("language")
		table.String("currency")
		table.Boolean("round_total").Default(false)
		table.Text("invoice_note").Nullable()
		table.Text("footer_note").Nullable()
		table.Decimal("default_vat_rate", 9, 6)
		table.String("vat_price_mode")
		table.Boolean("autoset_bank_account_by_currency").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "dashboard_layouts", func(table *schema.Blueprint) {
		table.ForeignID("membership_id").Primary().Constrained().CascadeOnDelete()
		table.JSONB("widgets")
		table.Timestamps()
	})
}
