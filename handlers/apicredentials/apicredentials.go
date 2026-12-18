package apicredentials

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Index(r *web.Request) *web.Response {
	credentials, err := actions.APICredentialsOf(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("ApiCredentials/Index", inertia.Props{"credentials": credentials})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.APICredentialForm]()
	if err != nil {
		return web.Fail(err)
	}
	issued, err := actions.CreateAPICredential(r, models.CurrentUser(r).ID, form)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "issuedCredential", issued)
	toast.Flash(r, "API_CREDENTIAL_CREATED")
	return web.RedirectRoute("api-credentials.index")
}

func Destroy(r *web.Request) *web.Response {
	credential, err := actions.ChildFromRoute[models.APICredential](r, "user_id", models.CurrentUser(r).ID, "credential")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RevokeAPICredential(r, models.CurrentUser(r).ID, credential.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "API_CREDENTIAL_REVOKED")
	return web.RedirectRoute("api-credentials.index")
}
