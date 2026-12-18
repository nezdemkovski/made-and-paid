package webhooks

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/support/toast"
)

func workspace(r *web.Request, component string, props inertia.Props) *web.Response {
	accountID := models.CurrentAccountID(r)
	props["webhooks"] = inertia.Lazy(func(ctx context.Context) ([]actions.WebhookSummary, error) {
		return actions.WebhooksOf(ctx, accountID)
	}).Live(events.AccountChanged{AccountID: accountID})
	props["eventGroups"] = models.WebhookEventGroups
	return inertia.Render(component, props)
}

func Index(r *web.Request) *web.Response {
	requests, err := actions.APIRequestCountsOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return workspace(r, "Webhooks/Index", inertia.Props{"apiRequests": requests})
}

func Create(r *web.Request) *web.Response {
	return workspace(r, "Webhooks/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.WebhookForm]()
	if err != nil {
		return web.Fail(err)
	}
	h, err := actions.CreateWebhook(r, models.CurrentAccountID(r), nil, form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "WEBHOOK_CREATED")
	return web.RedirectRoute("webhooks.show", &h)
}

func Show(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	h, err := actions.FromRoute[models.Webhook](r)
	if err != nil {
		return web.Fail(err)
	}
	deliveries, err := actions.WebhookDeliveriesOf(r, accountID, h.ID)
	if err != nil {
		return web.Fail(err)
	}
	return workspace(r, "Webhooks/Show", inertia.Props{
		"webhook":    h,
		"secret":     h.Secret.Value,
		"deliveries": inertia.Live(deliveries, events.AccountChanged{AccountID: accountID}),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.WebhookForm]()
	if err != nil {
		return web.Fail(err)
	}
	webhook, err := actions.FromRoute[models.Webhook](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateWebhook(r, models.CurrentAccountID(r), webhook.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "WEBHOOK_SAVED")
	return web.RedirectRoute("webhooks.show", &webhook)
}

func Destroy(r *web.Request) *web.Response {
	webhook, err := actions.FromRoute[models.Webhook](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteWebhook(r, models.CurrentAccountID(r), webhook.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "WEBHOOK_DELETED")
	return web.RedirectRoute("webhooks.index")
}
