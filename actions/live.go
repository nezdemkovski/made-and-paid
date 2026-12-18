package actions

import (
	"context"

	"go.laravel.com/db"
	laravelevent "go.laravel.com/event"

	"app/events"
	"app/models"
)

type AccountRevision struct {
	AccountID int64 `json:"accountId"`
	Revision  int64 `json:"revision"`
}

func CurrentAccountRevision(ctx context.Context) (AccountRevision, error) {
	id := models.CurrentAccountID(ctx)
	revision, err := db.Table("accounts").WhereEq("id", id).Value[int64](ctx, "live_revision")
	return AccountRevision{AccountID: id, Revision: revision}, err
}

func announceChange(ctx context.Context, accountID int64) error {
	if _, err := db.Table("accounts").WhereEq("id", accountID).Increment(ctx, "live_revision", 1); err != nil {
		return err
	}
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
