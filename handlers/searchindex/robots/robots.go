package robots

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	base := strings.TrimRight(config.From(r).App.URL, "/")
	return web.Text("User-agent: *\nAllow: /\n\nSitemap: " + base + "/sitemap.xml\n")
}
