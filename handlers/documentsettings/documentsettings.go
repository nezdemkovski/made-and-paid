package documentsettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/support/toast"
)

func Show(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	d, err := actions.DocumentSettingsOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	c, err := actions.CompanyOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	changed := events.AccountChanged{AccountID: accountID}
	modes := models.RegistryUpdateModes
	if !actions.CurrentCapabilities(r).CompanyRegistry {
		modes = []models.RegistryUpdateMode{}
		d.RegistryUpdates = models.RegistryUpdatesDisabled
	}
	return inertia.Render("Settings/Documents", inertia.Props{
		"registryModes": modes, "country": inertia.Live(c.Country, changed),
		"settings":   inertia.Live(d, changed),
		"vatPayer":   inertia.Live(c.VatPayer(), changed),
		"vatRates":   inertia.Live(actions.DocumentVatRates(r, c.Country), changed),
		"currencies": actions.CurrencyOptions(r), "languages": models.Languages,
		"paymentMethods": models.PaymentMethods, "vatPriceModes": models.VatPriceModes,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DocumentSettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveDocumentSettings(r, models.CurrentAccountID(r), form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DOCUMENT_SETTINGS_SAVED")
	return web.RedirectRoute("document-settings.show")
}
