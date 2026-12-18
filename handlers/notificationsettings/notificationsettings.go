package notificationsettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Show(r *web.Request) *web.Response {
	m, _ := models.CurrentMembership(r)
	settings, err := actions.NotificationSettingsOf(r, m, models.CurrentUser(r).Email)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("NotificationSettings/Show", inertia.Props{"settings": settings})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.NotificationSettingForm]()
	if err != nil {
		return web.Fail(err)
	}
	m, _ := models.CurrentMembership(r)
	if err := actions.SetNotificationGroups(r, m, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "NOTIFICATION_SETTINGS_SAVED")
	return web.RedirectRoute("notification-settings.show")
}
