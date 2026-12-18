package routes

import (
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/api/events"
	"app/handlers/api/resolvedtodos"
	"app/handlers/api/todoresolutions"
	"app/handlers/api/todos"
	"app/handlers/api/webhookretries"
	"app/handlers/api/webhooks"
)

func apiEventRoutes(route *routing.Router) {
	route.Get("/events", events.Index).Name("api.events.index")
	route.Get("/todos", todos.Index).Name("api.todos.index")
	route.Post("/todos/{todo}/resolution", todoresolutions.Store).Name("api.todo-resolutions.store")
	route.Delete("/todos/{todo}/resolution", todoresolutions.Destroy).Name("api.todo-resolutions.destroy")
	route.Post("/resolved-todos", resolvedtodos.Store).Name("api.resolved-todos.store")
	route.Middleware(accountaccess.OwnerOnly{}).Group(func(route *routing.Router) {
		route.Get("/webhooks", webhooks.Index).Name("api.webhooks.index")
		route.Post("/webhooks", webhooks.Store).Name("api.webhooks.store")
		route.Get("/webhooks/{webhook}", webhooks.Show).Name("api.webhooks.show")
		route.Patch("/webhooks/{webhook}", webhooks.Update).Name("api.webhooks.update")
		route.Delete("/webhooks/{webhook}", webhooks.Destroy).Name("api.webhooks.destroy")
		route.Post("/webhooks/{webhook}/deliveries/{delivery}/retry", webhookretries.Store).Name("api.webhook-retries.store")
	})
}
