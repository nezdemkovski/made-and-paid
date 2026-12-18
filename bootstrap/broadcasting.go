package bootstrap

import (
	"net/http"
	"net/url"
	"strconv"

	"go.laravel.com/broadcast"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const reverbConnection = "reverb"

type reverbClient struct {
	Key    string `json:"key"`
	Host   string `json:"host"`
	Port   int    `json:"port"`
	Scheme string `json:"scheme"`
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
			inertia.ViewData(r, "reverb", client)
		} else if r.Method != http.MethodGet && r.Header.Get("X-Inertia-Partial-Component") == "" {
			r = r.WithContext(broadcast.ToOthers(r.Context()))
		}
		return next(r)
	}
}
