package bootstrap

import (
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type plausibleClient struct {
	Domain   string `json:"domain"`
	Endpoint string `json:"endpoint"`
}

func plausibleClientOf(env *config.Env, appURL string) *plausibleClient {
	server := strings.TrimRight(env.String("PLAUSIBLE_URL"), "/")
	if server == "" {
		return nil
	}
	app, err := url.Parse(appURL)
	if err != nil || app.Hostname() == "" {
		return nil
	}
	return &plausibleClient{Domain: app.Hostname(), Endpoint: server + "/api/event"}
}

func analyticsView(client *plausibleClient) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		if r.Header.Get("X-Inertia") == "" {
			inertia.ViewData(r, "plausible", client)
		}
		return next(r)
	}
}
