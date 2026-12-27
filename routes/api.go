package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	throttle "go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accountaccess"
	"app/apiauth"
	"app/handlers/api/accounts"
	"app/handlers/api/progress"
	"app/handlers/api/users"
	"app/models"
)

const apiRequestsPerMinute = 400

func API(route *routing.Router, cfg *config.Config) {
	route = route.Name("api.")
	route.Get("/health/progress", progress.Show).Name("progress.show")

	authenticated := route.Middleware(auth.Authenticate{}, web.MiddlewareFunc(apiauth.Token), throttle.ThrottlePerMinute(apiRequestsPerMinute).WithBucket("api"))
	authenticated.Middleware(auth.RequireScopes(models.APIRead)).Get("/user", users.Show).Name("user.show")

	account := authenticated.Prefix("/accounts/{account}").Middleware(web.MiddlewareFunc(apiauth.Account))
	read := account.Middleware(auth.RequireScopes(models.APIRead))
	write := account.Middleware(auth.RequireScopes(models.APIWrite))
	read.Get("/", accounts.Show).Name("accounts.show")
	apiEventRoutes(read, write)
	apiWebhookRoutes(account.Middleware(auth.RequireScopes(models.APIWebhooks), accountaccess.OwnerOnly{}))
	apiContactRoutes(read, write)
	apiInventoryRoutes(read, write)
	apiGeneratorRoutes(read, write)
	apiExpenseRoutes(read, write)
	apiInvoiceRoutes(read, write)
}
