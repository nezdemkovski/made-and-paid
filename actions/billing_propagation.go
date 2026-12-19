package actions

import (
	"context"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type BillingPropagationCounts struct {
	Invoices    int `json:"invoices" db:"invoices"`
	Proformas   int `json:"proformas" db:"proformas"`
	Corrections int `json:"corrections" db:"corrections"`
	Estimates   int `json:"estimates" db:"estimates"`
	Total       int `json:"total" db:"total"`
	Locked      int `json:"locked" db:"locked"`
	OtherVat    int `json:"other_vat" db:"other_vat"`
}

const snapshotVatMode = `supplier->>'vat_mode'`

func issuedSince(table string) string {
	return "from " + table + " where account_id = ? and issued_on >= ? and draft = false and deleted_at is null"
}

func BillingPropagationCountsOf(ctx context.Context, accountID int64, since date.Date) (BillingPropagationCounts, error) {
	c, err := CompanyOf(ctx, accountID)
	if err != nil {
		return BillingPropagationCounts{}, err
	}
	mode := c.VatMode
	counts, err := db.SelectOne[BillingPropagationCounts](ctx, `with i as (select document_type, locked_at is not null as locked, `+snapshotVatMode+` <> ? as other_vat `+issuedSince("invoices")+`),
		e as (select `+snapshotVatMode+` <> ? as other_vat `+issuedSince("estimates")+`)
		select
			(select count(*) from i where not other_vat and document_type in (?, ?)) as invoices,
			(select count(*) from i where not other_vat and document_type = ?) as proformas,
			(select count(*) from i where not other_vat and document_type = ?) as corrections,
			(select count(*) from e where not other_vat) as estimates,
			(select count(*) from i where not other_vat) + (select count(*) from e where not other_vat) as total,
			(select count(*) from i where locked and not other_vat) as locked,
			(select count(*) from i where other_vat) + (select count(*) from e where other_vat) as other_vat`,
		mode, accountID, since, mode, accountID, since,
		models.DocumentTypeInvoice, models.DocumentTypeTaxDocument, models.DocumentTypeProforma, models.DocumentTypeCorrection)
	return counts, err
}

func PropagateBillingDetails(ctx context.Context, accountID int64, since date.Date) (int, error) {
	supplier, err := SupplierOf(ctx, accountID)
	if err != nil {
		return 0, err
	}
	updated := 0
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, table := range []string{"invoices", "estimates"} {
			res, err := db.Exec(ctx, "update "+table+" set supplier = (supplier - 'identities') || ?::jsonb, updated_at = ? where account_id = ? and issued_on >= ?"+
				" and draft = false and deleted_at is null and "+snapshotVatMode+" = ?",
				db.NewJSON(supplier), date.Now(ctx), accountID, since, supplier.VatMode)
			if err != nil {
				return err
			}
			n, err := res.RowsAffected()
			if err != nil {
				return err
			}
			updated += int(n)
		}
		if updated == 0 {
			return nil
		}
		return LogEvent(ctx, accountID, models.EventBillingPropagated, EventRefs{Detail: new(strconv.Itoa(updated))})
	})
	return updated, err
}
