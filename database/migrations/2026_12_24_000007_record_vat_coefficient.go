package migrations

import (
	"context"
	"go.laravel.com/db"
)

func recordVATCoefficient(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table expenses add column vat_coefficient smallint check (vat_coefficient between 0 and 94 or vat_coefficient = 100)")
	return err
}
