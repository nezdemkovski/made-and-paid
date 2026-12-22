package llms

import (
	"fmt"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/handlers/home"
	"app/languages"
)

func Show(r *web.Request) *web.Response {
	base := strings.TrimRight(config.From(r).App.URL, "/")
	var index strings.Builder
	index.WriteString(`# Made & Paid

> Open source invoicing and bookkeeping with local tax tools for Czech businesses.
> Fakturace a evidence nákladů s daňovými nástroji pro české firmy a OSVČ.

`)
	var names []string
	for _, l := range languages.Landing() {
		names = append(names, l.Name)
	}
	fmt.Fprintf(&index, "## %s\n\n", strings.Join(names, " / "))
	for _, page := range home.Pages() {
		fmt.Fprintf(&index, "- [%s](%s%s): %s\n", page.Content.Title, base, page.Path, page.Content.Description)
	}
	index.WriteString(`
## Documentation

- [Self-hosting](https://github.com/nezdemkovski/made-and-paid#self-hosting)
- [AI assistants and MCP](https://github.com/nezdemkovski/made-and-paid#ai-assistants)
- [Country support](https://github.com/nezdemkovski/made-and-paid#country-support)
- [AGPL-3.0-only](https://github.com/nezdemkovski/made-and-paid/blob/main/LICENSE)
`)
	return web.Text(index.String())
}
