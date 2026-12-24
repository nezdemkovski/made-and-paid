package migrations

import (
	"context"

	"go.laravel.com/db"
)

func preserveDocumentRates(ctx context.Context) error {
	_, err := db.Exec(ctx, `DO $migration$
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
 END $migration$`)
	return err
}
