package jobs

import (
	"context"

	"app/actions"
)

type PurgeOrphanFiles struct{}

func (PurgeOrphanFiles) Handle(ctx context.Context) error {
	_, err := actions.PurgeOrphanFiles(ctx)
	return err
}

type PurgeExports struct{}

func (PurgeExports) Handle(ctx context.Context) error {
	_, err := actions.PurgeExports(ctx)
	return err
}
