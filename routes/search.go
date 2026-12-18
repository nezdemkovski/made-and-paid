package routes

import (
	"go.laravel.com/routing"

	"app/handlers/searchindex"
	"app/handlers/searchindex/llms"
	"app/handlers/searchindex/robots"
)

func registerSearchIndex(route *routing.Router) {
	route.Get("/llms.txt", llms.Show).Name("llms.show")
	route.Get("/robots.txt", robots.Show).Name("robots.show")
	route.Get("/sitemap.xml", searchindex.Index).Name("sitemap.index")
}
