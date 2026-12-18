package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createMonetaryColumns(ctx context.Context) error {
	const totals = `
		ADD COLUMN subtotal numeric NOT NULL DEFAULT 0.00,
		ADD COLUMN total numeric NOT NULL DEFAULT 0.00`
	const localTotals = `
		ADD COLUMN subtotal_local numeric NOT NULL DEFAULT 0.00,
		ADD COLUMN total_local numeric NOT NULL DEFAULT 0.00`
	const tax = `
		ADD COLUMN vat_total numeric NOT NULL DEFAULT 0.00,
		ADD COLUMN rounding numeric NOT NULL DEFAULT 0.00`
	const paid = `
		ADD COLUMN paid_amount numeric NOT NULL DEFAULT 0.00,
		ADD COLUMN vat_total_local numeric NOT NULL DEFAULT 0.00`
	const payment = `
		ADD COLUMN amount numeric NOT NULL,
		ADD COLUMN account_amount numeric,
		ADD COLUMN local_amount numeric`
	const invoiceRemaining = "CASE WHEN total - advances_total < 0 THEN LEAST(0, total - advances_total - paid_amount) ELSE GREATEST(0, total - advances_total - paid_amount) END"
	const expenseRemaining = "GREATEST(0, total - paid_amount)"
	for _, ddl := range []string{
		"ALTER TABLE inventory_items ADD COLUMN purchase_price numeric, ADD COLUMN retail_price numeric NOT NULL DEFAULT 0.00",
		"ALTER TABLE inventory_moves ADD COLUMN currency_price numeric",
		"ALTER TABLE goals ADD COLUMN incomes numeric NOT NULL DEFAULT 0.00, ADD COLUMN expenses numeric NOT NULL DEFAULT 0.00",
		"ALTER TABLE deals ADD COLUMN amount numeric, ADD COLUMN amount_local numeric",
		"ALTER TABLE bank_accounts ADD COLUMN initial_balance numeric NOT NULL DEFAULT 0.00",
		"ALTER TABLE bank_movements ADD COLUMN amount numeric NOT NULL",
		"ALTER TABLE generators " + totals + "," + localTotals,
		"ALTER TABLE estimates " + totals + "," + tax + ", ADD COLUMN total_local numeric NOT NULL DEFAULT 0.00",
		"ALTER TABLE expense_generators " + totals + ", ADD COLUMN round_total boolean NOT NULL DEFAULT false, ADD COLUMN rounding numeric NOT NULL DEFAULT 0.00",
		"ALTER TABLE invoice_payments " + payment,
		"ALTER TABLE expense_payments " + payment,
		"ALTER TABLE invoices " + totals + "," + localTotals + "," + tax + "," + paid + ", ADD COLUMN advances_total numeric NOT NULL DEFAULT 0.00",
		"ALTER TABLE expenses " + totals + "," + localTotals + "," + tax + "," + paid + ", ADD COLUMN round_total boolean NOT NULL DEFAULT false",
		`ALTER TABLE invoices
			ADD COLUMN payable numeric GENERATED ALWAYS AS (total - advances_total) STORED,
			ADD COLUMN remaining numeric GENERATED ALWAYS AS (round(` + invoiceRemaining + `, scale(total))) STORED,
			ADD COLUMN overpayment numeric GENERATED ALWAYS AS (round(CASE WHEN total - advances_total < 0 THEN 0 ELSE GREATEST(0, paid_amount - (total - advances_total)) END, scale(total))) STORED,
			ADD COLUMN paid_percent integer GENERATED ALWAYS AS (CASE WHEN total - advances_total > 0 THEN LEAST(100, GREATEST(0, round(paid_amount * 100 / (total - advances_total))))::integer ELSE 0 END) STORED,
			ADD COLUMN remaining_local numeric GENERATED ALWAYS AS (round(CASE WHEN ` + invoiceRemaining + ` = 0 THEN 0 ELSE total_local - round((advances_total + paid_amount) * exchange_rate, scale(total_local)) END, scale(total_local))) STORED`,
		`ALTER TABLE expenses
			ADD COLUMN remaining numeric GENERATED ALWAYS AS (round(` + expenseRemaining + `, scale(total))) STORED,
			ADD COLUMN remaining_local numeric GENERATED ALWAYS AS (round(CASE WHEN ` + expenseRemaining + ` = 0 THEN 0 ELSE total_local - round(paid_amount * exchange_rate, scale(total_local)) END, scale(total_local))) STORED`,
	} {
		if _, err := db.Exec(ctx, ddl); err != nil {
			return err
		}
	}
	return nil
}
