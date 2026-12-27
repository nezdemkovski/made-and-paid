package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func moveToTrash[T any](ctx context.Context, id int64) error {
	now := date.Now(ctx)
	_, err := model.Query[T]().WhereEq("id", id).Update(ctx, db.Values{"deleted_at": now})
	return err
}

func restoreFromTrash[T any](ctx context.Context, id int64) error {
	_, err := model.Query[T]().WhereEq("id", id).Update(ctx, db.Values{"deleted_at": nil})
	return err
}

func pendingInvoiceDeliveries() *db.Query {
	return db.Table("email_messages").Join("mail_deliveries", "mail_deliveries.email_message_id", "=", "email_messages.id")
}

func purge[T any](ctx context.Context, id int64, files FileOwner) error {
	if files.key == invoiceColumn {
		pending, err := pendingInvoiceDeliveries().WhereEq("email_messages.invoice_id", id).Exists(ctx)
		if err != nil {
			return err
		}
		if pending {
			return errEmailInProgress
		}
	}
	return deleteDocuments[T](ctx, []int64{id}, files.key)
}

const (
	trashRetention = 120 * 24 * time.Hour
	trashBatchSize = 100
)

func PurgeTrash(ctx context.Context) error {
	cutoff := date.Now(ctx).Add(-trashRetention)
	if err := purgeExpired[models.Invoice](ctx, cutoff, invoiceColumn); err != nil {
		return err
	}
	if err := purgeExpired[models.Estimate](ctx, cutoff, estimateColumn); err != nil {
		return err
	}
	return purgeExpired[models.Expense](ctx, cutoff, expenseColumn)
}

func purgeExpired[T any](ctx context.Context, cutoff time.Time, column fileOwnerColumn) error {
	for {
		var count int
		err := db.Transaction(ctx, func(ctx context.Context) error {
			q := model.Query[T]().WhereLe("deleted_at", cutoff)
			if column == invoiceColumn {
				q = q.WhereNotExists(pendingInvoiceDeliveries().WhereColumn("email_messages.invoice_id", "=", "invoices.id"))
				q = q.WhereRaw("not exists (select 1 from email_messages where invoice_id = invoices.id and "+scheduledOZGRe+")", models.EmailScheduled)
			}
			ids, err := q.OrderBy("id").Limit(trashBatchSize).LockForUpdate().Pluck[int64](ctx, "id")
			if err != nil {
				return err
			}
			count = len(ids)
			return deleteDocuments[T](ctx, ids, column)
		})
		if err != nil || count < trashBatchSize {
			return err
		}
	}
}

func deleteDocuments[T any](ctx context.Context, ids []int64, column fileOwnerColumn) error {
	if len(ids) == 0 {
		return nil
	}
	files, err := model.Query[models.File]().WhereIn(string(column), ids).Get(ctx)
	if err != nil {
		return err
	}
	if err := deleteFiles(ctx, files); err != nil {
		return err
	}
	_, err = model.Query[T]().WhereIn("id", ids).Delete(ctx)
	return err
}
