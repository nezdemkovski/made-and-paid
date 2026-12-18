package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createFilesTables(ctx context.Context) error {
	err := schema.Create(ctx, "files", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("mime_type")
		table.BigInteger("size")
		table.String("path")
		table.ForeignID("expense_id").Nullable().Constrained().CascadeOnDelete()
		table.String("inbox_status").Nullable()
		table.Text("inbox_note").Nullable()
		table.Timestamps()
		table.ForeignID("invoice_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("estimate_id").Nullable().Constrained().CascadeOnDelete()

		table.Index("account_id", "inbox_status")
		table.Index("expense_id")
		table.Index("invoice_id")
		table.Index("estimate_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "appearances", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Unique().Constrained().CascadeOnDelete()
		table.String("theme")
		table.String("theme_color")
		table.Boolean("show_qr")
		table.String("header_cover")
		table.Boolean("condensed_lines")
		table.String("supplier_title")
		table.String("invoice_qr_message")
		table.String("expense_qr_message")
		table.Boolean("domestic_totals")
		table.String("webinvoice_history")
		table.Boolean("pdf_name_with_slug")
		table.Timestamps()
		table.ForeignID("logo_file_id").Nullable().References("files").NullOnDelete()
		table.ForeignID("signature_file_id").Nullable().References("files").NullOnDelete()
	})
}

func createTagsTables(ctx context.Context) error {
	err := schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("color")
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "create unique index tags_account_id_lower_name_unique on tags (account_id, lower(name))"); err != nil {
		return err
	}

	for _, document := range []string{"invoice", "estimate", "expense"} {
		err := schema.Create(ctx, document+"_tag", func(table *schema.Blueprint) {
			table.ForeignID(document + "_id").Constrained().CascadeOnDelete()
			table.ForeignID("tag_id").Constrained().CascadeOnDelete()
			table.Integer("position").Default(0)

			table.Primary(document+"_id", "tag_id")
			table.Index("tag_id")
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func createStorageDeletions(ctx context.Context) error {
	return schema.Create(ctx, "storage_deletions", func(table *schema.Blueprint) {
		table.String("path").Primary()
		table.Boolean("directory")
		table.Timestamp("retry_at")
		table.Index("retry_at")
	})
}

func addInvoiceImageReferences(ctx context.Context) error {
	return schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		for _, column := range []string{"logo_file_id", "signature_file_id"} {
			table.ForeignID(column).Nullable().References("files")
			table.Index(column)
		}
	})
}
