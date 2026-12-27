package routes

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	throttle "go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/assistantaccess"
	"app/handlers/connectedapps"
	"app/handlers/mcpapprovals"
	"app/handlers/mcpconsent"
	"app/mcpoauth"
	"app/mcpserver"
)

const mcpTokensPerMinute = 10

func MCP(app *laravel.Registrar, server *mcpoauth.Server) {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Get("/.well-known/oauth-authorization-server", server.Metadata).Name("oauth.metadata")
		route.Handle("GET "+mcpoauth.MetadataPath, server.ResourceMetadata()).Name("oauth.resource")
		consent := mcpconsent.Consent{Server: server}
		route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
			route.Get("/oauth/authorize", consent.Show).Name("oauth.consent.show").Middleware(throttle.ThrottlePerMinute(60).WithBucket("mcp-consent"))
			route.Post("/oauth/authorize", consent.Store).Name("oauth.consent.store")
			route.Get("/settings/user/connected-apps", connectedapps.Index).Name("connected-apps.index")
			route.Patch("/settings/user/connected-apps/{connection}", connectedapps.Update).Name("connected-apps.update")
			route.Patch("/settings/assistant-access/{company}", assistantaccess.Update).Name("assistant-access.update")
			route.Delete("/settings/user/connected-apps/{connection}", connectedapps.Destroy).Name("connected-apps.destroy")
			route.Get("/mcp/approvals/{approval}", mcpapprovals.Show).Name("mcp-approvals.show")
			route.Patch("/mcp/approvals/{approval}", mcpapprovals.Update).Name("mcp-approvals.update")
		})
	})
	app.Bare(func(route *routing.Router, _ *config.Config) {
		if server.AutomaticRegistration() {
			route.Handle("POST "+mcpoauth.ResourcePath+"/register", http.HandlerFunc(server.Register)).Name("api.mcp.register").Middleware(throttle.ThrottlePerMinute(10).WithBucket("mcp-register"))
		}
		route.Handle("POST "+mcpoauth.ResourcePath+"/token", http.HandlerFunc(server.Token)).Name("api.mcp.token").Middleware(throttle.ThrottlePerMinute(mcpTokensPerMinute).WithBucket("mcp-tokens"))
		route.Handle("POST "+mcpoauth.ResourcePath+"/revoke", http.HandlerFunc(server.Revoke)).Name("api.mcp.revoke").Middleware(throttle.ThrottlePerMinute(mcpTokensPerMinute).WithBucket("mcp-revoke"))
		route.Handle("POST "+mcpoauth.ResourcePath, server.Protect(mcpserver.Handler())).Name("api.mcp.dispatch").Middleware(throttle.ThrottlePerMinute(apiRequestsPerMinute).WithBucket("mcp"))
	})
}
