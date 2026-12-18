package home

import (
	"errors"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

type snapshot struct {
	Page
	HTML string
}

func (p Page) snapshot(r *web.Request, open bool) (snapshot, error) {
	s := snapshot{Page: p}
	if _, hot := vite.From(r.Context()).HotURL(); hot {
		return s, nil
	}
	file := "home-" + string(p.Language) + "-" + strconv.FormatBool(open) + ".html"
	b, err := os.ReadFile(filepath.Join(config.From(r).App.BasePath, "bootstrap", "ssr", file))
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	s.HTML = string(b)
	return s, err
}

func (s snapshot) Body(body template.HTML) template.HTML {
	return template.HTML(strings.Replace(string(body), `<div id="app"></div>`, `<div id="app" data-server-rendered="true">`+s.HTML+`</div>`, 1))
}
