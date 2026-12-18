package jobs

import (
	"context"

	"app/actions"
)

type PurgeWebhookDeliveries struct{}

func (PurgeWebhookDeliveries) Handle(ctx context.Context) error {
	return actions.PurgeWebhookDeliveries(ctx)
}
