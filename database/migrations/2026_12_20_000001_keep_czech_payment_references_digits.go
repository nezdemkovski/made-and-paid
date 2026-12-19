package migrations

import (
	"context"

	"go.laravel.com/db"
)

func keepCzechPaymentReferencesDigits(ctx context.Context) error {
	for _, table := range []string{"contacts", "invoices", "expenses", "expense_generators"} {
		if _, err := db.Exec(ctx, `update `+table+` set payment_reference = case
				when regexp_replace(payment_reference, '\D', '', 'g') ~ '^\d{1,10}$' then regexp_replace(payment_reference, '\D', '', 'g')
			end
			where payment_reference !~ '^\d{0,10}$'
				and account_id in (select account_id from companies where country = 'CZ')`); err != nil {
			return err
		}
	}
	return nil
}
