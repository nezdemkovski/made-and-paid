package actions

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/support/smtp"
)

type mailDelivery struct {
	ID         int64
	AcceptedAt *time.Time
}

func deliverOnce(ctx context.Context, key db.Values, send func() error, record func(context.Context, time.Time) error) error {
	q := db.Table("mail_deliveries")
	for column, value := range key {
		q = q.WhereEq(column, value)
	}
	values := db.Values{"started_at": date.Now(ctx)}
	maps.Copy(values, key)
	created, err := db.Table("mail_deliveries").InsertOrIgnore(ctx, values)
	if err != nil {
		return err
	}
	d, err := q.Select("id", "accepted_at").First[mailDelivery](ctx)
	if err != nil {
		return err
	}
	receipt := db.Table("mail_deliveries").WhereEq("id", d.ID)
	if created > 0 {
		if err := send(); err != nil {
			if errors.Is(err, smtp.ErrDeliveryUnknown) {
				return err
			}
			_, removeErr := receipt.Delete(ctx)
			if removeErr != nil {
				return errors.Join(err, removeErr)
			}
			return err
		}
		accepted := date.Now(ctx)
		if _, err := receipt.Update(ctx, db.Values{"accepted_at": accepted}); err != nil {
			return err
		}
		d.AcceptedAt = &accepted
	}
	if d.AcceptedAt == nil {
		return fmt.Errorf("mail delivery %d has an unknown outcome: %w", d.ID, errEmailInProgress)
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		removed, err := receipt.Delete(ctx)
		if err != nil || removed == 0 {
			return err
		}
		return record(ctx, *d.AcceptedAt)
	})
}
