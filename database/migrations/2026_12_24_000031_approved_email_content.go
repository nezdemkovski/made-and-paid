package migrations

import (
	"context"

	"go.laravel.com/db"
)

func approvedEmailContent(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table email_messages add column approved_content_hash text not null default ''"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "update email_messages set attachment_format = 'pdf' where attach_pdf and attachment_format = ''")
	return err
}
