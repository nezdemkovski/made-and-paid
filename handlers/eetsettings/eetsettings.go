package eetsettings

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/support/toast"
)

func Show(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	return inertia.Render("EetSettings/Show", inertia.Props{
		"settings": func(ctx context.Context) (actions.EetSettingsView, error) {
			return actions.EetSettingsViewOf(ctx, accountID)
		},
		"sales": inertia.Lazy(func(ctx context.Context) ([]models.EetSaleView, error) {
			return actions.LatestEetSalesOf(ctx, accountID)
		}).Live(events.AccountChanged{AccountID: accountID}),
	})
}

func Edit(r *web.Request) *web.Response {
	settings, err := actions.EetSettingsViewOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("EetSettings/Edit", inertia.Props{"settings": settings})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.EetSettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	saved, err := actions.SaveEetSettings(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	if saved.EicDiffers {
		toast.FlashWith(r, "EET_SAVED_EIC_DIFFERS", map[string]any{"eic": saved.CertificateEic})
	} else {
		toast.Flash(r, "EET_SAVED")
	}
	return web.RedirectRoute("eet-settings.show")
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.DisableEet(r, models.CurrentAccountID(r)); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EET_DISABLED")
	return web.RedirectRoute("eet-settings.show")
}
