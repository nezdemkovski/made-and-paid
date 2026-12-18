package bootstrap

import "go.laravel.com/web"

func searchVisibility(r *web.Request, next web.Next) *web.Response {
	if r.RouteIs("home", "home.cs", "robots.show", "sitemap.index", "llms.show") {
		return next(r)
	}
	return next(r).WithHeader("X-Robots-Tag", "noindex, nofollow")
}
