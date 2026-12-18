package jobs

import (
	"context"

	"app/actions"
)

type RecordWorkerProgress struct{}

func (RecordWorkerProgress) Handle(ctx context.Context) error {
	return actions.RecordWorkerProgress(ctx)
}
