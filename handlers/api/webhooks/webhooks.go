package webhooks

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const perPage = 40

type Webhook struct {
	ID         int64                    `json:"id"`
	URL        string                   `json:"url"`
	Active     bool                     `json:"active"`
	Events     []models.WebhookEvent    `json:"events"`
	CreatedAt  time.Time                `json:"created_at"`
	UpdatedAt  time.Time                `json:"updated_at"`
	Secret     string                   `json:"secret,omitempty"`
	Deliveries []models.WebhookDelivery `json:"deliveries"`
}

func Index(r *web.Request) *web.Response {
	page, err := actions.WebhookPageOf(r, models.CurrentAccountID(r), r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page)
}

func Show(r *web.Request) *web.Response {
	h, err := actions.APIWebhookFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	return webhook(r, h, http.StatusOK)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.WebhookForm]()
	if err != nil {
		return web.Fail(err)
	}
	h, err := actions.CreateWebhook(r, models.CurrentAccountID(r), new(auth.CurrentToken(r).ID), form)
	if err != nil {
		return web.Fail(err)
	}
	return savedWebhook(r, h.ID, http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	changes, err := r.Validate[actions.WebhookChanges]()
	if err != nil {
		return web.Fail(err)
	}
	h, err := actions.APIWebhookFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ChangeWebhook(r, models.CurrentAccountID(r), h.ID, changes); err != nil {
		return web.Fail(err)
	}
	return savedWebhook(r, h.ID, http.StatusOK)
}

func Destroy(r *web.Request) *web.Response {
	h, err := actions.APIWebhookFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteWebhook(r, models.CurrentAccountID(r), h.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func savedWebhook(r *web.Request, id int64, status int) *web.Response {
	h, err := actions.Find[models.Webhook](r, models.CurrentAccountID(r), id)
	if err != nil {
		return web.Fail(err)
	}
	return webhook(r, h, status)
}

func webhook(r *web.Request, h models.Webhook, status int) *web.Response {
	deliveries, err := actions.WebhookDeliveriesOf(r, h.AccountID, h.ID)
	if err != nil {
		return web.Fail(err)
	}
	view := Webhook{ID: h.ID, URL: h.URL, Active: h.Active, Events: h.Events.V, CreatedAt: h.CreatedAt, UpdatedAt: h.UpdatedAt, Deliveries: deliveries}
	if status == http.StatusCreated {
		view.Secret = h.Secret.Value
	}
	return web.JSON(view).WithStatus(status)
}
