package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createActivityTables(ctx context.Context) error {
	err := schema.Create(ctx, "events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.ForeignID("invoice_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("expense_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("estimate_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Nullable().Constrained().NullOnDelete()
		table.Text("detail").Nullable()
		table.Timestamp("created_at")

		table.Index("account_id", "created_at")
		table.Index("invoice_id")
		table.Index("expense_id")
		table.Index("estimate_id")
		table.Index("contact_id")
		table.JSONB("actor").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "todos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("category")
		table.String("key")
		table.Text("detail").Nullable()
		table.ForeignID("bank_movement_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("invoice_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("expense_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("expense_generator_id").Nullable().Constrained().CascadeOnDelete()
		table.Timestamp("resolved_at").Nullable()
		table.Timestamps()
		table.ForeignID("deal_next_step_id").Nullable().Constrained().CascadeOnDelete()

		table.Unique("account_id", "key")
		table.Index("account_id", "resolved_at")
		table.Index("bank_movement_id")
		table.Index("deal_next_step_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "exports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("format")
		table.JSONB("filters")
		table.Integer("count")
		table.ForeignID("file_id").Nullable().Unique().Constrained().CascadeOnDelete()
		table.String("file_name")
		table.BigInteger("size")
		table.Boolean("locked").Default(false)
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("created_at")
		table.String("status").Default("ready")

		table.Index("account_id", "created_at")
		table.Integer("omitted_count").Default(0)
	})
}

func createEmailTables(ctx context.Context) error {
	err := schema.Create(ctx, "email_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Unique().Constrained().CascadeOnDelete()
		table.String("sender_name").Nullable()
		table.String("reply_to").Nullable()
		table.String("smtp_host").Nullable()
		table.Integer("smtp_port").Nullable()
		table.Boolean("smtp_secure").Default(false)
		table.String("smtp_user").Nullable()
		table.Text("smtp_password").Nullable()
		table.String("smtp_from").Nullable()
		table.String("smtp_domain").Nullable()
		table.Boolean("smtp_enabled").Default(false)
		table.String("invoice_pdf_attachments").Default("disabled")
		table.String("estimate_pdf_attachments").Default("disabled")
		table.Boolean("scheduled_emails_enabled").Default(false)
		table.String("send_emails_since").Default("06:00")
		table.String("send_emails_until").Default("22:00")
		table.String("due_date_reminders").Default("disabled")
		table.Integer("due_date_reminder_days").Default(3)
		table.String("overdue_reminders").Default("disabled")
		table.Integer("overdue_reminder_days").Default(3)
		table.Boolean("repeated_reminders").Default(false)
		table.String("invoice_from_proforma_email").Default("manual")
		table.String("thank_you_email").Default("manual")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "email_templates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("language")
		table.String("subject")
		table.Text("body")
		table.Timestamps()

		table.Unique("account_id", "kind", "language")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "email_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("invoice_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("estimate_id").Nullable().Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("status")
		table.Text("to")
		table.Text("cc").Nullable()
		table.String("subject")
		table.Text("body")
		table.Boolean("attach_pdf").Default(false)
		table.Boolean("automatic").Default(false)
		table.Timestamp("scheduled_for").Nullable()
		table.Timestamp("sent_at").Nullable()
		table.Text("error").Nullable()
		table.Timestamps()
		table.Integer("attempts").Default(0)

		table.Index("account_id", "status")
		table.Index("invoice_id", "kind")
		table.Index("estimate_id")
		table.BigInteger("source_id").Nullable()
		table.BigInteger("recipient_contact_id").Nullable()
		table.Unique("invoice_id", "kind", "source_id")
	})
}

func createIntegrationTables(ctx context.Context) error {
	err := schema.Create(ctx, "feed_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("membership_id").Unique().Constrained().CascadeOnDelete()
		table.String("token").Unique()
		table.Timestamp("created_at")
		table.Timestamp("updated_at").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "api_credentials", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("client_id").Unique()
		table.String("secret_hash")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()

		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "webhooks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("api_credential_id").Nullable().Constrained().CascadeOnDelete()
		table.Index("api_credential_id", "account_id", "id")
		table.Text("url")
		table.Boolean("active").Default(true)
		table.Text("auth_header").Nullable()
		table.Text("secret")
		table.JSONB("events")
		table.Timestamps()

		table.Index("account_id")
		table.Date("overdue_scanned_on").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "webhook_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("webhook_id").Constrained().CascadeOnDelete()
		table.String("event")
		table.JSONB("payload")
		table.String("status").Default("pending")
		table.Integer("attempts").Default(0)
		table.Timestamp("next_attempt_at").Nullable()
		table.Integer("response_status").Nullable()
		table.Text("error").Nullable()
		table.Timestamp("delivered_at").Nullable()
		table.Timestamp("created_at")

		table.Index("webhook_id", "id")
		table.UUID("idempotency_key").Default(db.Raw("uuidv7()")).Unique()
		table.Index("status", "created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "notification_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("membership_id").Unique().Constrained().CascadeOnDelete()
		table.JSONB("email_groups")
		table.Date("last_digest_on").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("api_credential_id").Constrained().CascadeOnDelete()
		table.String("token_hash").Unique()
		table.Timestamp("expires_at")
		table.Timestamp("created_at")

		table.Index("api_credential_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "api_request_counts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.Date("month")
		table.BigInteger("requests").Default(0)

		table.Unique("account_id", "month")
	})
}

func createMailDeliveries(ctx context.Context) error {
	return schema.Create(ctx, "mail_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("email_message_id").Nullable().Unique().Constrained().CascadeOnDelete()
		table.ForeignID("notification_setting_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.String("period").Nullable()
		table.Timestamp("started_at")
		table.Timestamp("accepted_at").Nullable()
		table.Unique("notification_setting_id", "period")
		table.Unique("user_id", "period")
	})
}
