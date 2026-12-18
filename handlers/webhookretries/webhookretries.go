package webhookretries

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	webhook, err := actions.FromRoute[models.Webhook](r)
	if err != nil {
		return web.Fail(err)
	}
	delivery, err := actions.ChildFromRoute[models.WebhookDelivery](r, "webhook_id", webhook.ID, "delivery")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RetryWebhookDelivery(r, models.CurrentAccountID(r), webhook.ID, delivery.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "WEBHOOK_DELIVERY_RETRIED")
	return web.RedirectRoute("webhooks.show", &webhook)
}
