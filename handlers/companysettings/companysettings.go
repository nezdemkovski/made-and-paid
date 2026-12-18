package companysettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type ShowQuery struct {
	Edit validation.Sometimes[*string] `json:"edit,omitzero"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[ShowQuery]()
	if err != nil {
		return web.Fail(err)
	}
	p, err := actions.CompanyProfileOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/Company", inertia.Props{"company": p, "vatModes": actions.CompanyVatModes(p.Country), "editing": q.Edit.Present})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.CompanyForm]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	if err := actions.UpdateCompany(r, accountID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "COMPANY_SAVED")
	return web.RedirectRoute("company-settings.show")
}
