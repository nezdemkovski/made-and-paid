package jobs

import (
	"context"

	"app/actions"
)

type PurgeTrash struct{}

func (PurgeTrash) Handle(ctx context.Context) error { return actions.PurgeTrash(ctx) }
