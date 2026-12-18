package bootstrap

import (
	"net/http"
	"net/url"
	"strconv"

	"go.laravel.com/broadcast"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const reverbConnection = "reverb"

type reverbClient struct {
	Snapshot *actions.AccountRevision `json:"snapshot,omitempty"`
	Key      string                   `json:"key"`
	Host     string                   `json:"host"`
	Port     int                      `json:"port"`
	Scheme   string                   `json:"scheme"`
}

func reverbClientOf(cfg *config.Config) *reverbClient {
	if cfg.Broadcasting.Connection != reverbConnection {
		return nil
	}
	c := cfg.Broadcasting.Connections[reverbConnection]
	u, err := url.Parse(c.URL)
	if err != nil {
		return nil
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		return nil
	}
	return &reverbClient{Key: c.Key, Host: u.Hostname(), Port: port, Scheme: u.Scheme}
}

func broadcastingView(client *reverbClient) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		if r.Header.Get("X-Inertia") == "" {
			view := client
			if client != nil && r.Method == http.MethodGet && !r.ExpectsJSON() && models.CurrentAccountID(r) != 0 {
				revision, err := actions.CurrentAccountRevision(r)
				if err != nil {
					return web.Fail(err)
				}
				settings := *client
				settings.Snapshot = &revision
				view = &settings
			}
			inertia.ViewData(r, "reverb", view)
		} else if r.Method != http.MethodGet && r.Header.Get("X-Inertia-Partial-Component") == "" {
			r = r.WithContext(broadcast.ToOthers(r.Context()))
		}
		return next(r)
	}
}
