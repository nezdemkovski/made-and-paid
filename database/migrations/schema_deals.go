package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDealsTables(ctx context.Context) error {
	err := schema.Create(ctx, "deal_flows", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Index("account_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "deal_stages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deal_flow_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Index("deal_flow_id", "position")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "deals", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("contact_id").Constrained().RestrictOnDelete()
		table.ForeignID("deal_flow_id").Constrained().RestrictOnDelete()
		table.ForeignID("deal_stage_id").Constrained().RestrictOnDelete()
		table.ForeignID("owner_id").Nullable().References("users").NullOnDelete()
		table.String("name")
		table.String("currency")
		table.Decimal("exchange_rate", 18, 6).Default(1)
		table.Date("start_date")
		table.String("status").Default("open")
		table.Date("closed_on").Nullable()
		table.Timestamps()

		table.Index("account_id", "status")
		table.Index("contact_id")
		table.Index("deal_stage_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "deal_next_steps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deal_id").Constrained().CascadeOnDelete()
		table.ForeignID("assignee_id").Nullable().References("users").NullOnDelete()
		table.String("name")
		table.Date("due_on")
		table.Date("completed_on").Nullable()
		table.Timestamps()

		table.Index("deal_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "deal_notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deal_id").Constrained().CascadeOnDelete()
		table.Text("text")
		table.Timestamps()

		table.Index("deal_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "deal_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deal_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.Text("detail").Nullable()
		table.Timestamps()

		table.Index("deal_id")
	})
}
