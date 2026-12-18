package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createReportsAndTaxesTables(ctx context.Context) error {
	err := schema.Create(ctx, "report_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Unique().Constrained().CascadeOnDelete()
		table.String("goal_basis").Default("issued")
		table.Decimal("vat_turnover_limit", moneyTotal, moneyPlaces).Default(2000000)
		table.Decimal("vat_turnover_hard_limit", moneyTotal, moneyPlaces).Default(2536000)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "goals", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.Integer("year")
		table.Integer("month")
		table.Text("note").Nullable()
		table.Timestamps()

		table.Unique("account_id", "year", "month")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "vat_filing_profiles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Unique().Constrained().CascadeOnDelete()
		table.String("taxpayer_type").Nullable()
		table.String("tax_office").Nullable()
		table.String("tax_office_branch").Nullable()
		table.String("activity_code").Nullable()
		table.String("reverse_charge_code").Default("4")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "tax_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Unique().Constrained().CascadeOnDelete()
		table.String("accounting_type").Default("flat_rate")
		table.Integer("flat_rate").Nullable().Default(60)
		table.String("flat_tax_band").Nullable()
		table.String("oss_mode").Default("under_limit")
		for _, c := range []string{"tax_office", "main_activity", "data_box_number", "accounting_software"} {
			table.String(c).Nullable()
		}
		table.String("nationality")
		table.Integer("fiscal_year_start_month").Default(1)
		table.Boolean("tax_return_use_billing_details").Default(true)
		table.JSONB("tax_return_details")
		table.JSONB("tax_preparer")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "tax_years", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.Integer("year")
		table.Boolean("reduced_social_insurance").Default(false)
		table.JSONB("advances")
		table.JSONB("deductions")
		table.Boolean("apply_basic_discount").Default(true)
		table.Integer("spouse_months").Default(0)
		table.Integer("spouse_handicapped_months").Default(0)
		table.JSONB("children")
		table.Timestamps()
		table.Boolean("voluntary_social_insurance").Default(false)
		table.Decimal("employment_social_base", moneyTotal, moneyPlaces).Default(0)
		table.Boolean("eet_off").Default(false)

		table.Unique("account_id", "year")
	})
}

func createEetTables(ctx context.Context) error {
	err := schema.Create(ctx, "eet_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Unique().Constrained().CascadeOnDelete()
		table.Text("certificate")
		table.Text("certificate_password").Nullable()
		table.String("certificate_subject")
		table.Timestamp("certificate_expires_at")
		table.String("eic")
		table.String("unit_number")
		table.String("cash_register")
		table.Boolean("invoice_default").Default(false)
		table.Boolean("playground").Default(true)
		table.String("renewal_ack_id").Nullable()
		table.String("renewal_request_id").Nullable()
		table.Timestamp("renewal_poll_at").Nullable()
		table.Text("renewal_error").Nullable()
		table.Timestamp("renewal_failed_at").Nullable()
		table.Timestamp("renewal_warned_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "eet_sales", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.ForeignID("invoice_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("status")
		table.String("environment")
		table.String("number")
		table.Decimal("total", moneyTotal, moneyPlaces)
		table.Timestamp("sold_at")
		table.String("eic")
		table.String("unit_number")
		table.String("cash_register")
		table.Integer("attempts").Default(0)
		table.String("pok").Nullable()
		table.JSONB("warnings").Default("[]")
		table.Text("error").Nullable()
		table.String("transaction_id").Nullable()
		table.Text("request").Nullable()
		table.Text("reply").Nullable()
		table.Timestamp("last_attempt_at").Nullable()
		table.Timestamp("recorded_at").Nullable()
		table.Timestamps()

		table.Unique("invoice_id", "kind")
		table.Index("account_id", "created_at")
		table.Index("status")
	})
}

func createEetSaleAttempts(ctx context.Context) error {
	if err := schema.Create(ctx, "eet_sale_attempts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").Constrained().CascadeOnDelete()
		table.BigInteger("eet_sale_id")
		table.BigInteger("invoice_id")
		table.String("kind")
		table.String("environment")
		table.Timestamp("attempted_at")
		table.Boolean("resend")
		table.String("number")
		table.Decimal("total", moneyTotal, moneyPlaces)
		table.Timestamp("sold_at")
		table.String("status")
		table.String("error_code").Nullable()
		table.Text("error").Nullable()
		table.String("transaction_id").Nullable()
		table.JSONB("request").Nullable()
		table.JSONB("reply").Nullable()
		table.Index("account_id", "eet_sale_id", "id")
		table.Index("account_id", "invoice_id", "id")
	}); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `create function protect_eet_sale_attempts() returns trigger language plpgsql as $$
	begin
		if tg_op = 'DELETE' and not exists (select 1 from accounts where id = old.account_id) then
			return old;
		end if;
		raise exception 'EET sale attempts are immutable';
	end $$`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `create trigger protect_eet_sale_attempts before update or delete on eet_sale_attempts
		for each row execute function protect_eet_sale_attempts()`)
	return err
}
