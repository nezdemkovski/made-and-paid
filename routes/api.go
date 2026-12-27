package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	throttle "go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/apiauth"
	"app/handlers/api/accounts"
	"app/handlers/api/oauthtokens"
	"app/handlers/api/progress"
	"app/handlers/api/users"
)

const (
	apiRequestsPerMinute = 400
	apiTokensPerMinute   = 10
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/health/progress", progress.Show).Name("api.progress.show")
	route.Post("/oauth/token", oauthtokens.Store).
		Middleware(throttle.ThrottlePerMinute(apiTokensPerMinute).WithBucket("api-tokens")).Name("api.oauth-token.store")

	route.Middleware(auth.Authenticate{}, web.MiddlewareFunc(apiauth.Credential), throttle.ThrottlePerMinute(apiRequestsPerMinute).WithBucket("api")).Group(func(route *routing.Router) {
		route.Get("/user", users.Show).Name("api.user.show")

		route.Prefix("/accounts/{account}").Middleware(web.MiddlewareFunc(apiauth.Account)).Group(func(route *routing.Router) {
			route.Get("/", accounts.Show).Name("api.accounts.show")
			apiEventRoutes(route)
			apiContactRoutes(route)
			apiInventoryRoutes(route)
			apiGeneratorRoutes(route)
			apiExpenseRoutes(route)
			apiInvoiceRoutes(route)
		})
	})
}
