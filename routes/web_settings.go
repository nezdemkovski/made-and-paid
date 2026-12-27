package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accountaccess"
	"app/actions"
	"app/handlers/appearance"
	"app/handlers/appearancelogo"
	"app/handlers/appearancepreviews"
	"app/handlers/appearancesignature"
	"app/handlers/bankaccounts"
	"app/handlers/billingpropagation"
	"app/handlers/companysettings"
	"app/handlers/documentarchives"
	"app/handlers/documentsettings"
	"app/handlers/eetsettings"
	"app/handlers/emailsettings"
	"app/handlers/emailtemplates"
	"app/handlers/exchangerates"
	"app/handlers/numberseries"
	"app/handlers/smtpsettings"
	"app/handlers/tags"
	"app/handlers/webhookretries"
	"app/handlers/webhooks"
	"app/identity"
	"app/models"
)

func ownerSettingsRoutes(route *routing.Router) {
	route.Middleware(accountaccess.OwnerOnly{}).Group(func(route *routing.Router) {
		route.Get("/document-archive", documentarchives.Show).Middleware(accountaccess.Requires(func(c actions.CountryCapabilities) bool { return c.DocumentArchive })).Name("document-archive.show")
		route.Middleware(identity.RequirePassword()...).Group(func(route *routing.Router) {
			route.Get("/smtp/edit", smtpsettings.Edit).Name("smtp-settings.edit")
			route.Put("/smtp", smtpsettings.Update).Name("smtp-settings.update")
			route.Delete("/smtp", smtpsettings.Destroy).Name("smtp-settings.destroy")
		})

		route.Middleware(accountaccess.EET).Group(func(route *routing.Router) {
			route.Get("/eet", eetsettings.Show).Name("eet-settings.show")
			route.Middleware(identity.RequirePassword()...).Group(func(route *routing.Router) {
				route.Get("/eet/edit", eetsettings.Edit).Name("eet-settings.edit")
				route.Put("/eet", eetsettings.Update).Limits(web.Limits{Uploads: uploadLimit}).Name("eet-settings.update")
				route.Delete("/eet", eetsettings.Destroy).Name("eet-settings.destroy")
			})
		})

		route.Resource("webhooks", routing.Resource{
			Index:   webhooks.Index,
			Create:  webhooks.Create,
			Store:   webhooks.Store,
			Show:    webhooks.Show,
			Update:  webhooks.Update,
			Destroy: webhooks.Destroy,
		})
		route.Post("/webhooks/{webhook}/deliveries/{delivery}/retry", webhookretries.Store).Name("webhook-retries.store")
	})
}

func settingsRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionSettings}).Group(func(route *routing.Router) {
		route.Resource("number-series", routing.Resource{
			Index:     numberseries.Index,
			Store:     numberseries.Store,
			Update:    numberseries.Update,
			Destroy:   numberseries.Destroy,
			Parameter: "series",
		})

		route.Get("/company", companysettings.Show).Name("company-settings.show")
		route.Get("/company/edit", companysettings.Edit).Middleware(identity.RequirePassword()...).Name("company-settings.edit")
		route.Put("/company", companysettings.Update).Middleware(identity.RequirePassword()...).Name("company-settings.update")
		route.Get("/company/documents/edit", billingpropagation.Edit).Name("billing-propagation.edit")
		route.Put("/company/documents", billingpropagation.Update).Middleware(identity.RequirePassword()...).Name("billing-propagation.update")
		route.Get("/documents", documentsettings.Show).Name("document-settings.show")
		route.Put("/documents", documentsettings.Update).Name("document-settings.update")

		route.Get("/bank-accounts", bankaccounts.Index).Name("bank-accounts.index")
		route.Middleware(identity.RequirePassword()...).Resource("bank-accounts", routing.Resource{
			Store:   bankaccounts.Store,
			Update:  bankaccounts.Update,
			Destroy: bankaccounts.Destroy,
		})
		route.Resource("exchange-rates", routing.Resource{
			Index:   exchangerates.Index,
			Store:   exchangerates.Store,
			Update:  exchangerates.Update,
			Destroy: exchangerates.Destroy,
		})

		route.Singleton("appearance", routing.Singleton{
			Show:   appearance.Show,
			Update: appearance.Update,
		})
		route.Post("/appearance/preview", appearancepreviews.Store).Name("appearance-previews.store")
		route.Post("/appearance/logo", appearancelogo.Store).Name("appearance-logo.store")
		route.Delete("/appearance/logo", appearancelogo.Destroy).Name("appearance-logo.destroy")
		route.Post("/appearance/signature", appearancesignature.Store).Name("appearance-signature.store")
		route.Delete("/appearance/signature", appearancesignature.Destroy).Name("appearance-signature.destroy")

		route.Get("/emails", emailsettings.Show).Name("email-settings.show")
		route.Get("/emails/edit", emailsettings.Edit).Name("email-settings.edit")
		route.Put("/emails", emailsettings.Update).Name("email-settings.update").Precognitive()
		route.Get("/email-templates/{kind}/edit", emailtemplates.Edit).Name("email-templates.edit")
		route.Put("/email-templates/{kind}", emailtemplates.Update).Name("email-templates.update")
		route.Delete("/email-templates/{kind}", emailtemplates.Destroy).Name("email-templates.destroy")

		route.Resource("tags", routing.Resource{
			Index:   tags.Index,
			Store:   tags.Store,
			Update:  tags.Update,
			Destroy: tags.Destroy,
		})
	})
}
