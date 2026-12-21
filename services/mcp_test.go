package services

import (
	"slices"
	"testing"

	"go.laravel.com/config"

	"app/mcpscope"
)

const appClients = `[{"client_id":"assistant","name":"Assistant","redirect_uris":["https://assistant.example/callback"],"scopes":["company:read","contacts:write","mail:send","invoices:issue","offline_access"]}]`

func TestMCPProductionRollout(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{App: config.App{URL: "https://billing.example", Env: config.Production}, Session: config.Session{Driver: "database"}, Cache: config.Cache{Store: "database"}}
	env := map[string]string{}
	registry, err := mcpClients(config.NewEnv(env), cfg)
	if err != nil || registry.Name("claude-code") != "Claude Code" || registry.Name("made-and-paid-inspector") != "MCP Inspector" || !slices.Equal(registry.ResourceScopes(), mcpscope.All()) {
		t.Fatal("missing default clients or permissions", err)
	}
	env["MCP_ENABLED"] = "auto"
	http := *cfg
	http.App.URL = "http://localhost:8000"
	if clients, err := mcpClients(config.NewEnv(env), &http); err != nil || clients.Len() != 0 {
		t.Fatal("automatic MCP must leave HTTP installations running without OAuth", err)
	}
	if clients, err := mcpClients(config.NewEnv(env), cfg); err != nil || clients.Name("claude-code") != "Claude Code" {
		t.Fatal("automatic MCP did not register the default clients on HTTPS", err)
	}
	env["MCP_ENABLED"] = "true"
	env["MCP_CLIENTS"] = appClients
	registry, err = mcpClients(config.NewEnv(env), cfg)
	if err != nil || registry.Len() != 1 || len(registry.Scopes()) != 5 {
		t.Fatal(registry.Scopes(), err)
	}
	for _, change := range []func(*config.Config){
		func(c *config.Config) { c.App.URL = "http://billing.example" },
		func(c *config.Config) { c.App.URL = "https://billing.example/subpath" },
		func(c *config.Config) { c.App.Debug = true },
		func(c *config.Config) { c.Session.Secure = config.SecureNever },
		func(c *config.Config) { c.Session.Driver = "cookie" },
		func(c *config.Config) { c.Cache.Store = "discard" },
		func(c *config.Config) { c.Cache.Store = "memory" },
	} {
		bad := *cfg
		change(&bad)
		if _, err := mcpClients(config.NewEnv(env), &bad); err == nil {
			t.Fatal("unsafe MCP configuration accepted")
		}
	}
	env["MCP_ENABLED"] = "false"
	env["MCP_CLIENTS"] = "invalid"
	registry, err = mcpClients(config.NewEnv(env), cfg)
	if err != nil || registry.Len() != 0 {
		t.Fatal("MCP still enabled", err)
	}
}
