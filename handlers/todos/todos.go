package todos

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.TodoQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	items, err := actions.TodoPageOf(r, accountID, q, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	items = items.WithQueryString()
	if items.CurrentPage() > items.LastPage() {
		return web.Redirect(items.URL(items.LastPage()))
	}
	return inertia.Render("Todos/Index", inertia.Props{
		"items":   inertia.Live(items, events.AccountChanged{AccountID: accountID}),
		"summary": inertia.Lazy(func(ctx context.Context) (models.TodoSummary, error) { return actions.TodoSummaryOf(ctx, accountID) }).Live(events.AccountChanged{AccountID: accountID}),
		"feeds":   actions.CurrentFeedLinks,
		"filters": q, "categories": models.TodoCategories, "directions": models.PaymentDirections,
	})
}
