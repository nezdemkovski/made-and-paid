package migrations

import (
	"context"

	"go.laravel.com/db"
)

func contactInvoiceDelivery(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table contacts add column federal_recipient boolean not null default false, add column federal_references_required boolean not null default false, add column pdf_consent boolean not null default false")
	return err
}
