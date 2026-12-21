package bootstrap

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/home"
	"app/services"
)

var indexedRoutes = indexed()

func indexed() []string {
	names := []string{"robots.show", "sitemap.index", "llms.show"}
	for _, page := range home.Pages() {
		names = append(names, page.Name)
	}
	return names
}

func searchVisibility(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).LandingEnabled {
		if r.RouteIs("robots.show") {
			return web.Text("User-agent: *\nDisallow: /\n")
		}
		if r.RouteIs("sitemap.index", "llms.show") {
			return web.Abort(http.StatusNotFound)
		}
	} else if r.RouteIs(indexedRoutes...) {
		return next(r)
	}
	return next(r).WithHeader("X-Robots-Tag", "noindex, nofollow")
}
