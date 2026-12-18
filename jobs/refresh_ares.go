package jobs

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

type RefreshAresContact struct {
	AccountID int64
	ContactID int64
}

func (RefreshAresContact) JobOptions() queue.Options {
	return queue.Options{UniqueFor: 12 * time.Hour}
}

func (j RefreshAresContact) UniqueID() string {
	return strconv.FormatInt(j.ContactID, 10)
}

func (j RefreshAresContact) Handle(ctx context.Context) error {
	return actions.RefreshContactFromAres(ctx, j.AccountID, j.ContactID)
}
