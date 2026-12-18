package jobs

import (
	"context"

	"app/actions"
)

type PurgeAutosavedDrafts struct{}

func (PurgeAutosavedDrafts) Handle(ctx context.Context) error {
	_, err := actions.PurgeAutosavedDrafts(ctx)
	return err
}
