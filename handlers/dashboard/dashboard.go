package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/dashboardprops"
)

func Show(r *web.Request) *web.Response {
	props, err := dashboardprops.Live(r, r.URL.Query())
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Dashboard", props)
}
