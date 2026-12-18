package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accountrevision"
	"app/handlers/dashboard"
	"app/handlers/dashboardlayout"
	"app/handlers/events"
	"app/handlers/files"
	"app/handlers/notificationsettings"
	"app/handlers/resolvedtodos"
	"app/handlers/search"
	"app/handlers/todoresolutions"
	"app/handlers/todos"
)

func workspaceRoutes(route *routing.Router) {
	route.Get("/account-revision", accountrevision.Show).Name("account-revision.show")
	route.Get("/dashboard", dashboard.Show).Name("dashboard")
	route.Put("/dashboard/layout", dashboardlayout.Update).Name("dashboard-layout.update")
	route.Delete("/dashboard/layout", dashboardlayout.Destroy).Name("dashboard-layout.destroy")
	route.Post("/files", files.Store).Limits(web.Limits{Uploads: uploadLimit}).Name("files.store")
	route.Get("/files/{file}", files.Show).Name("files.show")
	route.Delete("/files/{file}", files.Destroy).Name("files.destroy")
	route.Get("/events", events.Index).Name("events.index")
	route.Get("/search", search.Index).Name("search.index")
	route.Get("/todos", todos.Index).Name("todos.index")
	route.Post("/todos/{todo}/resolution", todoresolutions.Store).Name("todo-resolutions.store")
	route.Delete("/todos/{todo}/resolution", todoresolutions.Destroy).Name("todo-resolutions.destroy")
	route.Post("/resolved-todos", resolvedtodos.Store).Name("resolved-todos.store")
	route.Get("/settings/notifications", notificationsettings.Show).Name("notification-settings.show")
	route.Put("/settings/notifications", notificationsettings.Update).Name("notification-settings.update")
}
