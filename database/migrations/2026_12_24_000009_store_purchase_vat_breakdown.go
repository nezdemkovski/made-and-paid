package migrations

import (
	"context"

	"go.laravel.com/db"
)

func storePurchaseVATBreakdown(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table expenses add column vat_rc_breakdown jsonb")
	return err
}
