package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func reportingAndDocumentRates(ctx context.Context) error {
	_, err := db.Exec(ctx, `
alter table report_settings alter column vat_turnover_hard_limit set default 2536500;

alter table expenses add column vat_car_limit boolean not null default false;

alter table expenses add column income_tax_cost numeric(20,2);

alter table exchange_rates
		add column valid_from date,
		add column valid_until date,
		add constraint exchange_rates_valid_period check (
			(valid_from is null and valid_until is null) or
			(valid_from is not null and valid_until is not null and valid_from <= valid_until)
		);

alter table invoices add column vat_turnover_class text;

alter table inventory_items add column net_realizable_price numeric(20,5);

alter table inventory_moves add column acquisition_cost numeric(20,5) not null default 0;

alter table invoices add column vat_domestic_rc boolean not null default false, add column vat_supply_count integer;

alter table expenses add column vat_special_service boolean not null default false;

alter table expenses add column vat_coefficient smallint check (vat_coefficient between 0 and 94 or vat_coefficient = 100);

create table vat_traveller_refunds (
 account_id bigint not null references accounts(id) on delete cascade,
 year integer not null,
 month smallint not null check (month between 1 and 12),
 amount numeric(16,2) not null check (amount >= 0),
 primary key(account_id,year,month)
 );

alter table expenses add column vat_rc_breakdown jsonb;

create table vat_settlements (
 account_id bigint not null references accounts(id) on delete cascade,
 year integer not null,
 period text not null check(period in ('12m','4q')),
 coefficient smallint not null check(coefficient between 0 and 100),
 previous_base numeric(14,0) not null,
 previous_claim numeric(14,0) not null,
 adjustment numeric(14,0) not null,
 primary key(account_id,year,period)
 );

alter table invoice_payments add column unspecified_advance boolean not null default false;

alter table invoices add column vat_turnover_amount numeric(20,2);

create table vat_turnover_adjustments (
 account_id bigint not null references accounts(id) on delete cascade,
 year integer not null check (year >= 2025),
 amount numeric(16,2) not null,
 note varchar(500) not null check (length(trim(note))>0),
 primary key(account_id,year)
 );

alter table expenses add column vat_car_used_on date check (vat_car_used_on is null or (vat_car_limit and vat_car_used_on between date '2024-01-01' and date '2026-12-31' and vat_car_used_on >= coalesce(taxable_fulfillment_due, issued_on)));

create table vat_supplements (
 account_id bigint not null references accounts(id) on delete cascade,
 year integer not null,
 period text not null,
import_standard_base numeric(14,0) not null,
import_standard_tax numeric(14,0) not null,
import_reduced_base numeric(14,0) not null,
import_reduced_tax numeric(14,0) not null,
vehicle_base numeric(14,0) not null,
vehicle_tax numeric(14,0) not null,
additional_tax numeric(14,0) not null,
customs_base numeric(14,0) not null,
customs_claim numeric(14,0) not null,
standard_base numeric(14,0) not null,
standard_claim numeric(14,0) not null,
reduced_base numeric(14,0) not null,
reduced_claim numeric(14,0) not null,
correction numeric(14,0) not null,
asset_change numeric(14,0) not null,
 primary key(account_id,year,period)
 );

alter table invoices add column vat_adjustment_notified_on date;

DO $migration$
 DECLARE
   relation regclass;
   balance text;
 BEGIN
   FOREACH relation IN ARRAY ARRAY['invoices', 'expenses', 'generators', 'expense_generators', 'estimates']::regclass[] LOOP
     SELECT pg_get_expr(d.adbin, d.adrelid) INTO balance
       FROM pg_attrdef d JOIN pg_attribute a ON a.attrelid=d.adrelid AND a.attnum=d.adnum
       WHERE d.adrelid=relation AND a.attname='remaining_local' AND a.attgenerated='s';
     IF balance IS NOT NULL THEN
       EXECUTE format('ALTER TABLE %s DROP COLUMN remaining_local', relation);
     END IF;
     EXECUTE format('ALTER TABLE %s ALTER COLUMN exchange_rate TYPE numeric,
       ADD CONSTRAINT document_rate_precision CHECK (abs(exchange_rate) < 1000000000000 AND scale(exchange_rate) <= 16)', relation);
     IF balance IS NOT NULL THEN
       EXECUTE format('ALTER TABLE %s ADD COLUMN remaining_local numeric GENERATED ALWAYS AS (%s) STORED', relation, balance);
     END IF;
   END LOOP;
 END $migration$;
`)
	if err != nil {
		return err
	}
	return schema.Alter(ctx, "exchange_rates", func(table *schema.Blueprint) {
		table.DropUnique("exchange_rates_account_id_currency_unique")
		table.Index("account_id", "currency", "valid_from", "valid_until")
	})
}
