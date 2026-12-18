package publicownershiptransfers

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/identity"
)

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	transfer, err := actions.TransferViewOf(r, token)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("PublicOwnershipTransfers/Show", inertia.Props{
		"transfer": transfer, "token": token, "minPasswordLength": identity.MinPasswordLength,
	})
}
