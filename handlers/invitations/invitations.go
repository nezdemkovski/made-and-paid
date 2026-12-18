package invitations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/identity"
)

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	invitation, err := actions.InvitationOf(r, token)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Invitations/Show", inertia.Props{"invitation": invitation, "token": token, "minPasswordLength": identity.MinPasswordLength})
}
