package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createContactsTable(ctx context.Context) error {
	return schema.Create(ctx, "contacts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("name")
		for _, c := range []string{"full_name", "email", "email_copy", "phone", "web", "street", "city", "zip",
			"registration_no", "vat_no", "local_tax_id", "payment_reference", "currency", "language", "legal_form",
			"bank_account", "iban", "swift_bic", "delivery_name", "delivery_street", "delivery_city",
			"delivery_zip", "delivery_country", "webinvoice_history"} {
			table.String(c).Nullable()
		}
		table.String("country")
		table.Boolean("update_from_ares").Nullable()
		table.Integer("due").Nullable()
		table.Boolean("has_delivery_address").Default(false)
		table.Boolean("archived").Default(false)
		table.Boolean("suggestion_enabled").Default(true)
		for _, c := range []string{"due_reminders", "overdue_reminders", "pdf_attachments", "estimate_pdf_attachments"} {
			table.Boolean(c).Nullable()
		}
		for _, c := range []string{"private_note", "custom_email_text", "proforma_email_text", "due_date_reminder_email_text",
			"overdue_email_text", "invoice_from_proforma_email_text", "thank_you_email_text", "custom_estimate_email_text"} {
			table.Text(c).Nullable()
		}
		table.Timestamps()

		table.Index("account_id", "name")
		table.Index("account_id", "registration_no")
		table.String("custom_id").Nullable()
		table.Index("account_id", "custom_id")
		table.UUID("edit_version").Default(db.Raw("uuidv7()"))
	})
}

func createInvoicesTables(ctx context.Context) error {
	err := schema.Create(ctx, "generators", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.ForeignID("contact_id").Nullable().Constrained().NullOnDelete()
		table.String("document_type")
		table.String("payment_method")
		table.String("custom_payment_method").Nullable()
		table.Boolean("hide_bank_account").Default(false)
		table.Integer("due")
		table.String("currency")
		table.Decimal("exchange_rate", 18, 6)
		table.String("language")
		table.ForeignID("bank_account_id").Nullable().Constrained().NullOnDelete()
		table.String("iban_visibility")
		table.String("order_number").Nullable()
		table.String("theme")
		table.Boolean("show_already_paid_note").Default(false)
		table.Text("note").Nullable()
		table.Text("footer_note").Nullable()
		table.Boolean("round_total").Default(false)
		table.String("vat_price_mode")
		table.Boolean("transferred_tax_liability").Default(false)
		table.JSONB("lines")
		table.JSONB("line_summaries")
		table.Boolean("recurring").Default(false)
		for _, c := range []string{"start_on", "next_occurrence_on", "end_on"} {
			table.Date(c).Nullable()
		}
		table.Boolean("active").Default(true)
		table.String("period_unit").Default("month")
		table.Integer("period_count").Default(1)
		table.Boolean("last_day_in_month").Default(false)
		table.Boolean("send_email").Default(false)
		table.Boolean("tax_date_at_end_of_last_month").Default(false)
		table.Timestamps()
		table.Boolean("fiscalization").Default(false)

		table.Index("account_id", "name")
		table.Index("recurring", "active", "next_occurrence_on")
		table.String("reverse_charge_code").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Nullable().Constrained().NullOnDelete()
		table.String("document_type")
		table.Boolean("draft").Default(false)
		table.Boolean("autosaved").Default(false)
		table.String("number").Nullable()
		table.ForeignID("number_series_id").Nullable().Constrained().NullOnDelete()
		table.String("number_period").Nullable()
		table.Integer("number_seq").Nullable()
		table.String("payment_reference").Nullable()
		table.String("status").Default("open")
		table.Date("issued_on")
		table.Date("taxable_fulfillment_due").Nullable()
		table.Date("due_on")
		table.Date("paid_on").Nullable()
		for _, c := range []string{"sent_at", "viewed_at", "cancelled_at", "locked_at"} {
			table.Timestamp(c).Nullable()
		}
		table.SoftDeletes()
		table.String("payment_method")
		table.String("custom_payment_method").Nullable()
		table.Boolean("hide_bank_account").Default(false)
		table.Integer("due")
		table.String("currency")
		table.Decimal("exchange_rate", 18, 6)
		table.String("language")
		table.ForeignID("bank_account_id").Nullable().Constrained().NullOnDelete()
		for _, c := range []string{"bank_account_number", "iban", "swift_bic", "order_number"} {
			table.String(c).Nullable()
		}
		table.String("iban_visibility")
		table.String("theme")
		table.Boolean("show_already_paid_note").Default(false)
		table.Text("note").Nullable()
		table.Text("footer_note").Nullable()
		table.Boolean("round_total").Default(false)
		table.String("vat_price_mode")
		table.Boolean("transferred_tax_liability").Default(false)
		table.JSONB("lines")
		table.JSONB("line_summaries")
		table.JSONB("supplier")
		table.JSONB("client")
		table.JSONB("vat_rows")
		table.JSONB("vat_rows_after_advances").Nullable()
		table.String("proforma_followup").Nullable()
		for _, c := range []string{"proforma_id", "settled_by_id", "corrected_invoice_id"} {
			table.ForeignID(c).Nullable().References("invoices").NullOnDelete()
		}
		table.BigInteger("estimate_id").Nullable()
		table.ForeignID("generator_id").Nullable().Constrained().NullOnDelete()
		table.JSONB("advances")
		table.String("token").Unique()
		table.Text("private_note").Nullable()
		table.Timestamps()
		table.JSONB("appearance").Nullable()
		table.String("reverse_charge_code").Nullable()
		table.Boolean("fiscalization").Default(false)

		table.Index("account_id", "issued_on")
		table.Index("number_series_id", "number_period")
		table.Index("estimate_id")
		table.Unique("account_id", "document_type", "number")
		table.String("custom_id").Nullable()
		table.Index("account_id", "custom_id")
		table.UUID("edit_version").Default(db.Raw("uuidv7()"))
		table.UUID("draft_key").Nullable()
		table.Unique("account_id", "draft_key")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "invoice_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("invoice_id").Constrained().CascadeOnDelete()
		table.Date("paid_on")
		table.String("payment_reference").Nullable()
		table.ForeignID("bank_account_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("tax_document_id").Nullable().References("invoices").NullOnDelete()
		table.Timestamps()
	})
}

func createEstimatesTable(ctx context.Context) error {
	err := schema.Create(ctx, "estimates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Nullable().Constrained().NullOnDelete()
		table.Boolean("draft").Default(false)
		table.Boolean("autosaved").Default(false)
		table.String("number").Nullable()
		table.ForeignID("number_series_id").Nullable().Constrained().NullOnDelete()
		table.String("number_period").Nullable()
		table.Integer("number_seq").Nullable()
		table.String("status").Default("open")
		table.String("document_type")
		table.Date("issued_on")
		table.Date("expires_on")
		for _, c := range []string{"sent_at", "ordered_at", "rejected_at", "invoiced_at", "viewed_at"} {
			table.Timestamp(c).Nullable()
		}
		table.ForeignID("invoice_id").Nullable().References("invoices").NullOnDelete()
		table.String("currency")
		table.Decimal("exchange_rate", 18, 6)
		table.String("language")
		table.String("order_number").Nullable()
		table.Text("note").Nullable()
		table.Text("footer_note").Nullable()
		table.Boolean("round_total").Default(false)
		table.String("vat_price_mode")
		table.JSONB("lines")
		table.JSONB("line_summaries")
		table.JSONB("supplier")
		table.JSONB("client")
		table.JSONB("vat_rows")
		table.String("token").Unique()
		table.Text("private_note").Nullable()
		table.SoftDeletes()
		table.Timestamps()
		table.ForeignID("deal_id").Nullable().Constrained().NullOnDelete()

		table.Index("account_id", "issued_on")
		table.Index("number_series_id", "number_period")
		table.Unique("account_id", "number")
		table.Index("deal_id")
		table.String("custom_id").Nullable()
		table.Index("account_id", "custom_id")
		table.UUID("edit_version").Default(db.Raw("uuidv7()"))
		table.UUID("draft_key").Nullable()
		table.Unique("account_id", "draft_key")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.Foreign("estimate_id").References("estimates").NullOnDelete()
	})
}

func createExpensesTables(ctx context.Context) error {
	err := schema.Create(ctx, "expense_generators", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.ForeignID("contact_id").Nullable().Constrained().NullOnDelete()
		table.Boolean("draft").Default(true)
		table.String("document_type")
		for _, c := range []string{"original_number", "payment_reference"} {
			table.String(c).Nullable()
		}
		table.Text("description").Nullable()
		table.Date("start_on")
		table.Boolean("last_day_in_month").Default(false)
		table.Integer("period_count").Default(1)
		table.String("period_unit").Default("month")
		table.Date("end_on").Nullable()
		table.Integer("due")
		table.Boolean("remind_due_date").Default(true)
		table.Boolean("tax_deductible").Default(true)
		table.String("payment_method")
		table.String("custom_payment_method").Nullable()
		for _, c := range []string{"bank_account_number", "iban", "swift_bic"} {
			table.String(c).Nullable()
		}
		table.String("currency")
		table.Decimal("exchange_rate", 18, 6)
		table.String("reverse_charge_code").Nullable()
		table.Integer("vat_deduction_percent").Nullable()
		table.String("vat_price_mode")
		table.Boolean("transferred_tax_liability").Default(false)
		table.JSONB("lines")
		table.JSONB("line_summaries")
		table.JSONB("vat_rows")
		table.Integer("occurrences").Default(0)
		table.Date("next_occurrence_on").Nullable()
		table.Boolean("active").Default(true)
		table.Timestamps()
		table.JSONB("tags").Default("[]")

		table.Index("account_id")
		table.Index("active", "next_occurrence_on")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "expenses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Nullable().Constrained().NullOnDelete()
		table.Boolean("draft").Default(false)
		table.String("number").Nullable()
		table.ForeignID("number_series_id").Nullable().Constrained().NullOnDelete()
		table.String("number_period").Nullable()
		table.BigInteger("number_seq").Nullable()
		for _, c := range []string{"original_number", "payment_reference"} {
			table.String(c).Nullable()
		}
		table.Text("description").Nullable()
		table.String("status").Default("open")
		table.String("document_type")
		table.Date("issued_on")
		for _, c := range []string{"received_on", "taxable_fulfillment_due", "due_on", "paid_on"} {
			table.Date(c).Nullable()
		}
		table.String("payment_method")
		table.String("custom_payment_method").Nullable()
		table.Boolean("remind_due_date").Default(true)
		table.Boolean("tax_deductible").Default(true)
		for _, c := range []string{"bank_account_number", "iban", "swift_bic"} {
			table.String(c).Nullable()
		}
		table.String("currency")
		table.Decimal("exchange_rate", 18, 6)
		table.String("vat_price_mode")
		table.Boolean("transferred_tax_liability").Default(false)
		table.JSONB("supplier").Nullable()
		table.JSONB("lines")
		table.JSONB("line_summaries")
		table.JSONB("vat_rows")
		table.Text("private_note").Nullable()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("locked_at").Nullable()
		table.SoftDeletes()
		table.Timestamps()
		table.ForeignID("generator_id").Nullable().References("expense_generators").NullOnDelete()
		table.Boolean("vat_payer").Default(false)
		table.String("reverse_charge_code").Nullable()
		table.Integer("vat_deduction_percent").Nullable()

		table.Index("account_id", "issued_on")
		table.Index("number_series_id", "number_period")
		table.Unique("account_id", "number")
		table.String("custom_id").Nullable()
		table.Index("account_id", "custom_id")
		table.UUID("edit_version").Default(db.Raw("uuidv7()"))
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "expense_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("expense_id").Constrained().CascadeOnDelete()
		table.Date("paid_on")
		table.String("payment_reference").Nullable()
		table.ForeignID("bank_account_id").Nullable().Constrained().NullOnDelete()
		table.Timestamps()
	})
}

func indexInvoiceRelations(ctx context.Context) error {
	if _, err := db.Exec(ctx, `CREATE INDEX invoices_live_proforma ON invoices (proforma_id)
		WHERE deleted_at IS NULL AND proforma_id IS NOT NULL`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `CREATE INDEX invoices_live_correction ON invoices (corrected_invoice_id)
		WHERE deleted_at IS NULL AND corrected_invoice_id IS NOT NULL`)
	return err
}
