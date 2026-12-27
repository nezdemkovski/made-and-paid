package routes

import (
	"go.laravel.com/routing"

	"app/handlers/api/events"
	"app/handlers/api/resolvedtodos"
	"app/handlers/api/todoresolutions"
	"app/handlers/api/todos"
	"app/handlers/api/webhookretries"
	"app/handlers/api/webhooks"
)

func apiEventRoutes(read, write *routing.Router) {
	read.Get("/events", events.Index).Name("events.index")
	read.Get("/todos", todos.Index).Name("todos.index")
	write.Post("/todos/{todo}/resolution", todoresolutions.Store).Name("todo-resolutions.store")
	write.Delete("/todos/{todo}/resolution", todoresolutions.Destroy).Name("todo-resolutions.destroy")
	write.Post("/resolved-todos", resolvedtodos.Store).Name("resolved-todos.store")
}

func apiWebhookRoutes(manage *routing.Router) {
	manage.Resource("webhooks", routing.Resource{Index: webhooks.Index, Store: webhooks.Store, Show: webhooks.Show, Update: webhooks.Update, Destroy: webhooks.Destroy})
	manage.Post("/webhooks/{webhook}/deliveries/{delivery}/retry", webhookretries.Store).Name("webhook-retries.store")
}
