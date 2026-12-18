package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBankAccountsTables(ctx context.Context) error {
	err := schema.Create(ctx, "bank_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("number").Nullable()
		table.String("iban").Nullable()
		table.String("swift_bic").Nullable()
		table.String("currency")
		table.Boolean("is_default").Default(false)
		table.String("kind").Default("bank")
		table.String("balance_visibility").Default("do_not_record")
		table.Boolean("active").Default(true)
		table.Timestamps()
		table.Boolean("pairing").Default(true)
		table.Boolean("expense_pairing").Default(false)
		table.Boolean("payment_adjustment").Default(false)

		table.Index("account_id", "kind")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "exchange_rates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("currency")
		table.Decimal("rate", 14, 6)
		table.Timestamps()

		table.Unique("account_id", "currency")
	})
}

func createBankMovementsTables(ctx context.Context) error {
	err := schema.Create(ctx, "bank_statements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("bank_account_id").Constrained().CascadeOnDelete()
		table.String("format")
		table.String("file_name")
		for _, c := range []string{"imported", "duplicates", "paired", "unpaired"} {
			table.Integer(c).Default(0)
		}
		table.Timestamps()

		table.Index("bank_account_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "bank_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("bank_account_id").Constrained().NoActionOnDelete()
		table.String("origin").Default("manual")
		table.Date("paid_on")
		table.String("payment_reference").Nullable()
		table.Text("note").Nullable()
		table.String("counterparty").Nullable()
		table.String("counterparty_account").Nullable()
		table.ForeignID("contact_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("invoice_payment_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("expense_payment_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("statement_id").Nullable().References("bank_statements").NullOnDelete()
		table.String("external_id").Nullable()
		table.String("pairing_state").Default("none")
		table.ForeignID("matched_invoice_payment_id").Nullable().References("invoice_payments").NullOnDelete()
		table.ForeignID("matched_expense_payment_id").Nullable().References("expense_payments").NullOnDelete()
		table.Timestamps()

		table.Unique("bank_account_id", "external_id")
		table.Index("account_id", "pairing_state")
		table.Index("bank_account_id", "paid_on")
		table.Index("invoice_payment_id")
		table.Index("expense_payment_id")
	})
}
