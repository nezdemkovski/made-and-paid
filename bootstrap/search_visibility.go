package bootstrap

import (
	"go.laravel.com/web"

	"app/handlers/home"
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
	if r.RouteIs(indexedRoutes...) {
		return next(r)
	}
	return next(r).WithHeader("X-Robots-Tag", "noindex, nofollow")
}
