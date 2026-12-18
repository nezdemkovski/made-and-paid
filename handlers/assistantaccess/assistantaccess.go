package assistantaccess

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.CompanyMCPAccessForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("company")
	if err != nil {
		return web.Fail(err)
	}
	if id != models.CurrentAccountID(r) {
		return web.Abort(404)
	}
	if err = actions.SetCompanyMCPAccess(r, models.CurrentUser(r).ID, id, form.Enabled); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("members.index")
}
