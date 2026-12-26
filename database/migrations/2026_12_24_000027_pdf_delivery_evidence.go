package migrations

import (
	"context"

	"go.laravel.com/db"
)

func pdfDeliveryEvidence(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table email_messages add column pdf_consent boolean not null default false, add column pdf_basis text not null default ''")
	return err
}
