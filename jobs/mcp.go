package jobs

import (
	"context"

	"app/actions"
)

type PurgeExpiredMCPAccess struct{}

func (PurgeExpiredMCPAccess) Handle(ctx context.Context) error {
	return actions.PurgeExpiredMCPAccess(ctx)
}
