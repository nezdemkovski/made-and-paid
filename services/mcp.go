package services

import (
	"errors"
	"net/url"

	"go.laravel.com/config"

	"app/mcpoauth/clients"
)

func mcpClients(env *config.Env, cfg *config.Config) (clients.Registry, error) {
	var empty clients.Registry
	local := cfg.App.Env == config.Local || cfg.App.Env == config.Testing
	auto := env.String("MCP_ENABLED") == "auto"
	if !auto && !env.Bool("MCP_ENABLED", true) {
		return empty, nil
	}
	if !local {
		u, err := url.Parse(cfg.App.URL)
		if err != nil || u.Hostname() == "" || u.User != nil || cfg.App.URL != u.Scheme+"://"+u.Host {
			return empty, errors.New("MCP requires an HTTPS origin in APP_URL")
		}
		if auto && u.Scheme == "http" {
			return empty, nil
		}
		if u.Scheme != "https" {
			return empty, errors.New("MCP requires an HTTPS origin in APP_URL")
		}
		if cfg.App.Debug || cfg.Session.Secure == config.SecureNever {
			return empty, errors.New("MCP requires debug mode off and secure session cookies")
		}
		if cfg.Session.Driver != "database" && cfg.Session.Driver != "redis" || cfg.Cache.Store != "database" && cfg.Cache.Store != "redis" {
			return empty, errors.New("MCP requires database or Redis sessions and cache")
		}
	}
	return clients.Parse(env.String("MCP_CLIENTS"))
}
