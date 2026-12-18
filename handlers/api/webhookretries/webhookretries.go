package webhookretries

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	webhook, err := actions.APIWebhookFromRoute(r)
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
	if err := model.Refresh(r, &delivery); err != nil {
		return web.Fail(err)
	}
	return web.JSON(delivery).WithStatus(http.StatusCreated)
}
