package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func indexDocumentPaymentsAndContacts(ctx context.Context) error {
	if err := schema.Alter(ctx, "invoice_payments", func(table *schema.Blueprint) {
		table.Index("invoice_id", "paid_on", "id")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "expense_payments", func(table *schema.Blueprint) {
		table.Index("expense_id", "paid_on", "id")
	}); err != nil {
		return err
	}
	for _, name := range []string{"invoices", "expenses", "estimates"} {
		if err := schema.Alter(ctx, name, func(table *schema.Blueprint) {
			table.Index("contact_id", "account_id", "issued_on", "id")
		}); err != nil {
			return err
		}
	}
	return nil
}
