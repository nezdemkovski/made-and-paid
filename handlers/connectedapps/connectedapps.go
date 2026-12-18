package connectedapps

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/mcpoauth"
	"app/models"
	"app/services"
	"app/support/toast"
)

func Index(r *web.Request) *web.Response {
	connections, err := actions.ConnectedAppsOf(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	companies, err := actions.AssistantCompaniesOf(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("User/ConnectedApps", inertia.Props{
		"automaticRegistration": services.From(r).MCPClients.Automatic(),
		"connections":           connections, "companies": companies,
		"serverUrl": strings.TrimSuffix(config.From(r).App.URL, "/") + mcpoauth.ResourcePath,
		"claude":    services.From(r).MCPClients.SupportsClaudeCommand(),
	}).WithHeader("Cache-Control", "no-store")
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.DisconnectApp(r, models.CurrentUser(r).ID, r.PathValue("connection")); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "MCP_APP_DISCONNECTED")
	return web.RedirectRoute("connected-apps.index")
}

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[struct {
		Scopes []string `json:"scopes"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if err = actions.RestrictConnectedApp(r, models.CurrentUser(r).ID, r.PathValue("connection"), input.Scopes); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("connected-apps.index")
}
