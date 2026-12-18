package listeners

import (
	"context"

	"go.laravel.com/queue"

	"app/actions"
	"app/events"
	"app/support/webhooks"
)

type DeliverWebhook struct {
	DeliveryID int64
}

func QueueWebhookDelivery(e events.WebhookDeliveryQueued) DeliverWebhook {
	return DeliverWebhook{DeliveryID: e.DeliveryID}
}

func (DeliverWebhook) JobOptions() queue.Options {
	return queue.Options{Tries: webhooks.MaxAttempts, Backoff: webhooks.Backoff, Timeout: 2 * webhooks.Timeout}
}

func (j DeliverWebhook) Handle(ctx context.Context) error {
	return actions.DeliverWebhook(ctx, j.DeliveryID)
}

func (j DeliverWebhook) Failed(ctx context.Context, _ error) error {
	return actions.FailPendingWebhookDelivery(ctx, j.DeliveryID)
}
