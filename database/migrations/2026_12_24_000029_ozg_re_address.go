package migrations

import (
	"context"

	"go.laravel.com/db"
)

func ozgReAddress(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table email_settings add column ozg_re_address text")
	return err
}
