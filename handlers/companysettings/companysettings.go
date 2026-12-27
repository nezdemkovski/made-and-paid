package companysettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Show(r *web.Request) *web.Response {
	return show(r, false)
}

func Edit(r *web.Request) *web.Response {
	return show(r, true)
}

func show(r *web.Request, editing bool) *web.Response {
	p, err := actions.CompanyProfileOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/Company", inertia.Props{"company": p, "vatModes": actions.CompanyVatModes(p.Country), "editing": editing})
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
