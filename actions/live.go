package actions

import (
	"context"

	"go.laravel.com/db"
	laravelevent "go.laravel.com/event"

	"app/events"
)

func announceChange(ctx context.Context, accountID int64) error {
	return laravelevent.Dispatch(ctx, events.AccountChanged{AccountID: accountID})
}

func changeAccountData(ctx context.Context, accountID int64, change func(context.Context) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := change(ctx); err != nil {
			return err
		}
		return announceChange(ctx, accountID)
	})
}
