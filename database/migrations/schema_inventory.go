package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventoryTables(ctx context.Context) error {
	err := schema.Create(ctx, "inventory_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.Text("name")
		table.String("sku").Nullable()
		table.String("article_number_type").Default("ian")
		table.String("article_number").Nullable()
		table.String("suggest_for").Default("both")
		table.String("unit_name").Nullable()
		table.Decimal("min_quantity", quantityTotal, quantityPlaces).Nullable()
		table.Decimal("max_quantity", quantityTotal, quantityPlaces).Nullable()
		table.Boolean("allow_below_zero").Default(false)
		table.JSONB("retail_prices")
		table.String("supply_type").Default("goods")
		table.Text("private_note").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Unique("account_id", "sku")
		table.Index("account_id", "kind")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "inventory_moves", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("inventory_item_id").Constrained().CascadeOnDelete()
		table.Date("moved_on")
		table.Decimal("quantity", quantityTotal, quantityPlaces)
		table.Decimal("price", 16, 5).Default(0)
		table.String("currency")
		table.Boolean("opening").Default(false)
		table.ForeignID("invoice_id").Nullable().Constrained().CascadeOnDelete()
		table.Integer("line_position").Nullable()
		table.Text("private_note").Nullable()
		table.Timestamps()
		table.ForeignID("expense_id").Nullable().Constrained().CascadeOnDelete()

		table.Index("inventory_item_id", "moved_on")
		table.Index("account_id", "moved_on")
		table.Index("invoice_id")
		table.Index("expense_id")
	})
}
