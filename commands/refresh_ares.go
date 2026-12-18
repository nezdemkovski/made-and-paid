package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/queue"

	"app/actions"
	"app/jobs"
	"app/models"
)

type RefreshAres struct{}

func (*RefreshAres) Name() string        { return "contacts:refresh-ares" }
func (*RefreshAres) Description() string { return "Refresh eligible Czech contacts from ARES" }
func (*RefreshAres) Run(ctx context.Context, out *console.Console) error {
	contacts := actions.AresContacts().Select("id", "account_id")
	for c, err := range contacts.LazyByID[models.Contact](ctx, 100, "id") {
		if err != nil {
			return err
		}
		if _, err := queue.Dispatch(ctx, jobs.RefreshAresContact{AccountID: c.AccountID, ContactID: c.ID}); err != nil {
			return err
		}
	}
	return nil
}
