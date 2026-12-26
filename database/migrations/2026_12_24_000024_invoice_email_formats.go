package migrations

import (
	"context"

	"go.laravel.com/db"
)

func invoiceEmailFormats(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table contacts add column invoice_email_format text"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "alter table email_messages add column sender_membership_id bigint, add column attachment_format text not null default ''")
	return err
}
