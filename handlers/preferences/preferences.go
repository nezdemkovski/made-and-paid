package preferences

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Preferences/Show", inertia.Props{"appThemes": models.AppThemes})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.PreferencesForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdatePreferences(r, models.CurrentUser(r).ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "PREFERENCES_SAVED")

	return web.Back()
}
