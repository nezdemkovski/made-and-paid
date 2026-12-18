package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/acceptedinvitations"
	"app/handlers/accountmemberships"
	"app/handlers/accounts"
	"app/handlers/apicredentials"
	"app/handlers/currentaccount"
	"app/handlers/members"
	"app/handlers/ownershiptransfers"
	"app/handlers/preferences"
	"app/identity"
)

func accountRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/accepted-invitations/create", acceptedinvitations.Create).Name("accepted-invitations.create")
		route.Post("/accepted-invitations", acceptedinvitations.Store).Name("accepted-invitations.store")
		route.Get("/settings", identity.ShowUser).Name("settings.index")
		route.Prefix("/settings").Group(func(route *routing.Router) {
			route.Get("/accounts", accounts.Index).Name("accounts.index")
			route.Post("/accounts", accounts.Store).Name("accounts.store")
			route.Put("/current-account", currentaccount.Update).Name("current-account.update")
			route.Delete("/accounts/{account}/membership", accountmemberships.Destroy).Name("account-memberships.destroy")
			route.Singleton("interface", routing.Singleton{
				Show:   preferences.Show,
				Update: preferences.Update,
			})
			route.Middleware(identity.ConfirmedPassword{}).Group(func(route *routing.Router) {
				route.Get("/user/api-credentials", apicredentials.Index).Name("api-credentials.index")
				route.Post("/user/api-credentials", apicredentials.Store).Name("api-credentials.store")
				route.Delete("/user/api-credentials/{credential}", apicredentials.Destroy).Name("api-credentials.destroy")
			})

			route.Middleware(accountaccess.OwnerOnly{}).Group(func(route *routing.Router) {
				route.Post("/members", members.Store).Name("members.store").Precognitive()
				route.Resource("members", routing.Resource{
					Index:   members.Index,
					Update:  members.Update,
					Destroy: members.Destroy,
				})
				route.Delete("/current-account", currentaccount.Destroy).Middleware(identity.ConfirmedPassword{}).Name("current-account.destroy")
				route.Get("/ownership-transfers/create", ownershiptransfers.Create).Name("ownership-transfers.create")
				route.Post("/ownership-transfers", ownershiptransfers.Store).Name("ownership-transfers.store")
				route.Delete("/ownership-transfers/{transfer}", ownershiptransfers.Destroy).Name("ownership-transfers.destroy")
			})
		})
	})
}
