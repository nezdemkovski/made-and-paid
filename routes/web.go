package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accountaccess"
	"app/actions"
	"app/handlers/home"
	"app/handlers/monthlysummary"
	"app/identity"
)

const uploadLimit = 26 << 20

var documentLimits = web.Limits{Fields: 5000}

func Web(route *routing.Router, cfg *config.Config) {
	registerSearchIndex(route)
	for _, page := range home.Pages() {
		route.Get(page.Path, page.Show).Name(page.Name).Middleware(auth.RedirectIfAuthenticated{})
	}

	identity.Routes(route, identity.Options{
		InvitationRoute: "invitations.show",
		CanSignUp:       actions.CanSignUp,
		DeletingUser:    actions.AssertOwnsNoAccount,
		SavedProfile:    monthlysummary.Update,
		ChangedEmail:    actions.UpdateMembershipEmails,
	})
	accountRoutes(route)
	route.Middleware(auth.Authenticate{}, accountaccess.Member{}).Group(func(route *routing.Router) {
		workspaceRoutes(route)
		route.Prefix("/settings").Group(ownerSettingsRoutes)
		inventoryRoutes(route)
		dealRoutes(route)
		reportRoutes(route)
		invoiceBulkRoutes(route)
		expenseBulkRoutes(route)
		exportRoutes(route)
		route.Prefix("/settings").Group(settingsRoutes)
		contactRoutes(route)
		invoiceRoutes(route)
		expenseRoutes(route)
	})
	publicRoutes(route)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
