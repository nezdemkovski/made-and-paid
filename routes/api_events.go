package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/api/events"
	"app/handlers/api/resolvedtodos"
	"app/handlers/api/todoresolutions"
	"app/handlers/api/todos"
	"app/handlers/api/webhookretries"
	"app/handlers/api/webhooks"
	"app/models"
)

func apiEventRoutes(route *routing.Router) {
	route.Get("/events", events.Index).Middleware(auth.RequireScopes(models.APIRead)).Name("api.events.index")
	route.Get("/todos", todos.Index).Middleware(auth.RequireScopes(models.APIRead)).Name("api.todos.index")
	route.Post("/todos/{todo}/resolution", todoresolutions.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.todo-resolutions.store")
	route.Delete("/todos/{todo}/resolution", todoresolutions.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.todo-resolutions.destroy")
	route.Post("/resolved-todos", resolvedtodos.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.resolved-todos.store")
	route.Middleware(auth.RequireScopes(models.APIWebhooks), accountaccess.OwnerOnly{}).Group(func(route *routing.Router) {
		route.Get("/webhooks", webhooks.Index).Name("api.webhooks.index")
		route.Post("/webhooks", webhooks.Store).Name("api.webhooks.store")
		route.Get("/webhooks/{webhook}", webhooks.Show).Name("api.webhooks.show")
		route.Patch("/webhooks/{webhook}", webhooks.Update).Name("api.webhooks.update")
		route.Delete("/webhooks/{webhook}", webhooks.Destroy).Name("api.webhooks.destroy")
		route.Post("/webhooks/{webhook}/deliveries/{delivery}/retry", webhookretries.Store).Name("api.webhook-retries.store")
	})
}
