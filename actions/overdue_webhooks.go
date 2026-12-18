package actions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func scanOverdueWebhooks(ctx context.Context, accountID int64, today date.Date) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		hooks, err := model.Query[models.Webhook]().WhereEq("account_id", accountID).WhereEq("active", true).
			WhereGroup(func(q *model.Builder[models.Webhook]) *model.Builder[models.Webhook] {
				return q.WhereNull("overdue_scanned_on").OrWhereLt("overdue_scanned_on", today)
			}).
			WhereGroup(func(q *model.Builder[models.Webhook]) *model.Builder[models.Webhook] {
				return q.WhereJSONContains("events", models.WebhookInvoiceOverdue).
					OrWhereGroup(func(q *model.Builder[models.Webhook]) *model.Builder[models.Webhook] {
						return q.WhereJSONContains("events", models.WebhookExpenseOverdue)
					})
			}).
			OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		for _, h := range hooks {
			from := date.Of(h.UpdatedAt.In(models.AccountLocation(ctx)))
			if h.OverdueScannedOn != nil {
				from = *h.OverdueScannedOn
			}
			if !from.Before(today) {
				continue
			}
			if slices.Contains(h.Events.V, models.WebhookInvoiceOverdue) {
				invoices := db.Table("invoices as i").WhereEq("i.account_id", accountID).WhereRaw(liveInvoice).
					WhereGe("i.due_on", from).WhereRaw(overdueInvoiceIn("i"), models.InvoiceOpen, models.InvoiceSent, today)
				if err := sendOverdueWebhooks(ctx, h, models.WebhookInvoiceOverdue, invoices, invoiceWebhookBody); err != nil {
					return err
				}
			}
			if slices.Contains(h.Events.V, models.WebhookExpenseOverdue) {
				expenses := db.Table("expenses as e").WhereEq("e.account_id", accountID).WhereRaw(liveExpense).
					WhereEq("e.status", models.ExpenseOpen).WhereGe("e.due_on", from).WhereLt("e.due_on", today)
				if err := sendOverdueWebhooks(ctx, h, models.WebhookExpenseOverdue, expenses, expenseWebhookBody); err != nil {
					return err
				}
			}
			if _, err := db.Table("webhooks").WhereEq("id", h.ID).Update(ctx, db.Values{"overdue_scanned_on": today}); err != nil {
				return err
			}
		}
		return nil
	})
}

func sendOverdueWebhooks[T any](ctx context.Context, h models.Webhook, event models.WebhookEvent, documents *db.Query, snapshot func(context.Context, T) (map[string]any, error)) error {
	for document, err := range documents.LazyByID[T](ctx, sweepPageSize, "id") {
		if err != nil {
			return err
		}
		body, err := snapshot(ctx, document)
		if err != nil {
			return err
		}
		if err := dispatchWebhooks(ctx, h.AccountID, []models.Webhook{h}, event, nil, body); err != nil {
			return err
		}
	}
	return nil
}
