package searchindex

import (
	"encoding/xml"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/handlers/home"
)

type sitemap struct {
	XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	URLs    []entry  `xml:"url"`
}

type entry struct {
	Location string `xml:"loc"`
}

func Index(r *web.Request) *web.Response {
	base := strings.TrimRight(config.From(r).App.URL, "/")
	var document sitemap
	for _, page := range home.Pages() {
		document.URLs = append(document.URLs, entry{Location: base + page.Path})
	}
	data, err := xml.Marshal(document)
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(xml.Header+string(data)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}
