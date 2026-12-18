package taxsettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/support/toast"
)

func Show(r *web.Request) *web.Response {
	s, err := actions.TaxSettingsOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Taxes/Settings", inertia.Props{
		"settings": inertia.Live(s, events.AccountChanged{AccountID: models.CurrentAccountID(r)}), "accountingTypes": models.AccountingTypes, "flatRates": models.FlatRates,
		"flatTaxBands": models.FlatTaxBands, "ossModes": models.OssModes,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.TaxSettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateTaxSettings(r, models.CurrentAccountID(r), form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "TAX_SETTINGS_SAVED")
	return web.RedirectRoute("tax-settings.show")
}
