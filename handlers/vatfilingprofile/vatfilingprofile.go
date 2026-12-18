package vatfilingprofile

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/support/toast"
)

func Show(r *web.Request) *web.Response {
	p, err := actions.VatFilingProfileOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("VatStatements/Profile", inertia.Props{"profile": inertia.Live(p, events.AccountChanged{AccountID: models.CurrentAccountID(r)}), "taxpayerTypes": models.TaxpayerTypes})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.VatFilingProfileForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveVatFilingProfile(r, models.CurrentAccountID(r), form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "VAT_FILING_PROFILE_SAVED")
	return web.Back()
}
