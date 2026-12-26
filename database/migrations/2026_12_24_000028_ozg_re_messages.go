package migrations

import (
	"context"

	"go.laravel.com/db"
)

func ozgReMessages(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table email_messages add column ozg_re boolean not null default false"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "create unique index email_messages_ozg_re_active on email_messages(account_id, invoice_id) where ozg_re and status in ('scheduled','sent')")
	return err
}
